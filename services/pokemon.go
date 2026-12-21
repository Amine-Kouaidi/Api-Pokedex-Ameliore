package services

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"pokedex/api"
	"pokedex/models"
)

// FichierCache : la liste est aussi gardée dans un fichier,
// comme ça le site marche encore si l'API est en panne
var FichierCache = "data/pokemon.json"

const (
	dureeCache = 1 * time.Hour    // la liste est gardée 1 heure
	dureePanne = 1 * time.Minute  // API en panne : on réessaie après 1 minute
	dureeEchec = 10 * time.Second // rien du tout à afficher : on réessaie vite
)

// "verrou" protège les variables (on le garde très peu de temps).
// "chargement" évite de demander la liste deux fois en même temps.
var (
	verrou     sync.Mutex
	chargement sync.Mutex

	toutes   []models.Pokemon
	parID    = map[int]models.Pokemon{}
	expireLe time.Time // après cette heure, la liste est trop vieille
	fiches   = map[int]models.Pokemon{}

	derniereErreur error
	erreurLe       time.Time
)

// Prechauffer charge la liste au démarrage pour que le 1er visiteur n'attende pas
func Prechauffer() {
	// le fichier d'abord (c'est immédiat), puis l'API pour avoir du neuf
	if lireFichier() {
		log.Println("liste lue depuis", FichierCache)
	}
	chargement.Lock()
	defer chargement.Unlock()
	_, err := rafraichir()
	if err != nil {
		log.Println("préchargement impossible :", err)
		return
	}
	log.Println("liste des Pokémon prête")
}

// ViderCache efface tout (utile pour les tests)
func ViderCache() {
	verrou.Lock()
	defer verrou.Unlock()
	toutes = nil
	parID = map[int]models.Pokemon{}
	fiches = map[int]models.Pokemon{}
	expireLe = time.Time{}
	derniereErreur = nil
}

// lireCache donne la liste en mémoire et dit si elle est encore fraîche
func lireCache() ([]models.Pokemon, bool) {
	verrou.Lock()
	defer verrou.Unlock()
	return toutes, len(toutes) > 0 && time.Now().Before(expireLe)
}

// GetAll donne la liste de tous les Pokémon (triés par numéro)
func GetAll() ([]models.Pokemon, error) {
	liste, fraiche := lireCache()
	if fraiche {
		return liste, nil
	}

	// la liste est vieille : on la donne quand même tout de suite,
	// et on va chercher la nouvelle en arrière-plan
	if len(liste) > 0 {
		if chargement.TryLock() {
			go func() {
				defer chargement.Unlock()
				rafraichir()
			}()
		}
		return liste, nil
	}

	// aucune liste : là, il faut attendre
	chargement.Lock()
	defer chargement.Unlock()

	// quelqu'un l'a peut-être chargée pendant qu'on attendait
	liste, _ = lireCache()
	if len(liste) > 0 {
		return liste, nil
	}
	verrou.Lock()
	err, recente := derniereErreur, time.Since(erreurLe) < dureeEchec
	verrou.Unlock()
	if err != nil && recente {
		return nil, err // ça vient de rater, pas la peine d'attendre encore
	}
	return rafraichir()
}

// rafraichir demande la liste à l'API (il faut avoir pris "chargement" avant)
func rafraichir() ([]models.Pokemon, error) {
	recue, err := api.GetAllPokemon()
	if err == nil {
		recue = nettoyer(recue)
		if len(recue) > 0 {
			garderListe(recue, dureeCache)
			sauverFichier(recue)
			return recue, nil
		}
		err = models.ErrUnavailable // réponse vide
	}
	log.Println("API indisponible :", err)

	// l'API ne répond pas : on garde l'ancienne liste, sinon le fichier
	ancienne, _ := lireCache()
	if len(ancienne) == 0 && lireFichier() {
		ancienne, _ = lireCache()
	}

	verrou.Lock()
	defer verrou.Unlock()
	if len(ancienne) > 0 {
		expireLe = time.Now().Add(dureePanne)
		return ancienne, nil
	}
	derniereErreur = err
	erreurLe = time.Now()
	return nil, err
}

// nettoyer enlève les faux Pokémon (numéro 0) et trie par numéro
func nettoyer(liste []models.Pokemon) []models.Pokemon {
	var resultat []models.Pokemon
	for _, p := range liste {
		if p.ID != 0 {
			resultat = append(resultat, p)
		}
	}
	sort.Slice(resultat, func(i, j int) bool {
		return resultat[i].ID < resultat[j].ID
	})
	return resultat
}

// garderListe range la liste en mémoire pour un certain temps
func garderListe(liste []models.Pokemon, duree time.Duration) {
	index := map[int]models.Pokemon{}
	for _, p := range liste {
		index[p.ID] = p
	}

	verrou.Lock()
	defer verrou.Unlock()
	toutes = liste
	parID = index
	expireLe = time.Now().Add(duree)
}

func sauverFichier(liste []models.Pokemon) {
	octets, err := json.Marshal(liste)
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(FichierCache), 0o755)
	err = os.WriteFile(FichierCache, octets, 0o644)
	if err != nil {
		log.Println("cache fichier non sauvé :", err)
	}
}

// lireFichier charge le fichier. La liste est peut-être vieille,
// alors on la garde avec une durée de 0 (elle sera vite remplacée).
func lireFichier() bool {
	octets, err := os.ReadFile(FichierCache)
	if err != nil {
		return false
	}
	var liste []models.Pokemon
	err = json.Unmarshal(octets, &liste)
	if err != nil {
		return false
	}
	liste = nettoyer(liste)
	if len(liste) == 0 {
		return false
	}
	garderListe(liste, 0)
	return true
}

// GetPokemonRapide regarde d'abord dans la liste déjà chargée.
// C'est mieux pour l'équipe et les combats : pas 6 appels à l'API.
func GetPokemonRapide(id int) (models.Pokemon, error) {
	p, ok := existe(id)
	if ok {
		return p, nil
	}
	return GetPokemon(id)
}

// GetPokemon donne un Pokémon avec son numéro
func GetPokemon(id int) (models.Pokemon, error) {
	if id < 1 {
		return models.Pokemon{}, models.ErrBadRequest
	}

	// déjà demandé avant ?
	verrou.Lock()
	p, trouve := fiches[id]
	verrou.Unlock()
	if trouve {
		return p, nil
	}

	p, err := api.GetPokemon(id)
	if err == nil {
		verrou.Lock()
		fiches[id] = p
		verrou.Unlock()
		return p, nil
	}
	if errors.Is(err, models.ErrNotFound) {
		return models.Pokemon{}, err
	}

	// l'API ne répond pas : on cherche dans la grande liste
	liste, erreurListe := GetAll()
	if erreurListe == nil {
		for _, p := range liste {
			if p.ID == id {
				return p, nil
			}
		}
		return models.Pokemon{}, models.ErrNotFound
	}
	return models.Pokemon{}, err
}

// existe dit si ce numéro est dans la liste (liste déjà chargée)
func existe(id int) (models.Pokemon, bool) {
	verrou.Lock()
	defer verrou.Unlock()
	p, ok := parID[id]
	return p, ok
}
