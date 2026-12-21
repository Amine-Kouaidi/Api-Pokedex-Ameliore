package controllers

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"pokedex/helpers"
	"pokedex/models"
	"pokedex/services"
)

const (
	cookieCombat         = "combat"
	cookiePalmaresCombat = "palmares"
)

// PageChoixCombat : les données de la page combat_choix.html
type PageChoixCombat struct {
	Moi         string // déjà rempli si on vient d'une fiche
	Adversaire  string
	Noms        []string
	Equipe      []models.Pokemon
	EnCours     bool
	Palmares    Palmares
	Message     string
	Difficultes []OptionTri
}

var difficultes = []OptionTri{
	{models.NiveauFacile, "Facile"},
	{models.NiveauNormal, "Normal"},
	{models.NiveauDifficile, "Difficile"},
}

// lireCodeCombat donne le code du combat (vide s'il n'y en a pas)
func lireCodeCombat(r *http.Request) string {
	cookie, err := r.Cookie(cookieCombat)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// retourChoix renvoie vers la page de choix avec un message
func retourChoix(w http.ResponseWriter, r *http.Request, message string) {
	http.Redirect(w, r, "/combat?message="+url.QueryEscape(message), http.StatusSeeOther)
}

// CombatChoix affiche la page pour préparer un combat
func CombatChoix(w http.ResponseWriter, r *http.Request) {
	options, err := services.GetOptions()
	if err != nil {
		Erreur(w, err)
		return
	}
	equipe, err := membresEquipe(r)
	if err != nil {
		Erreur(w, err)
		return
	}

	page := PageChoixCombat{
		Moi:         nomSiNumero(r.URL.Query().Get("moi")),
		Adversaire:  nomSiNumero(r.URL.Query().Get("adversaire")),
		Noms:        options.Noms,
		Equipe:      equipe,
		Palmares:    lirePalmares(r, cookiePalmaresCombat),
		Message:     r.URL.Query().Get("message"),
		Difficultes: difficultes,
	}
	combat, err := services.LireCombat(lireCodeCombat(r))
	page.EnCours = err == nil && !combat.Fini()
	helpers.Render(w, "combat_choix.html", page)
}

// nomSiNumero transforme "25" en "Pikachu" (plus joli dans le champ)
func nomSiNumero(texte string) string {
	numero, err := strconv.Atoi(texte)
	if err != nil {
		return texte
	}
	p, err := services.GetPokemonRapide(numero)
	if err != nil {
		return texte
	}
	return p.Name.Fr
}

// CombatCommencer crée un nouveau combat
func CombatCommencer(w http.ResponseWriter, r *http.Request) {
	niveau := r.FormValue("niveau")
	if niveau != models.NiveauFacile && niveau != models.NiveauDifficile {
		niveau = models.NiveauNormal
	}

	var equipe, adversaires []models.Pokemon
	if r.FormValue("mode") == "equipe" {
		membres, err := membresEquipe(r)
		if err != nil {
			Erreur(w, err)
			return
		}
		if len(membres) == 0 {
			retourChoix(w, r, "Ton équipe est vide : ajoute au moins un Pokémon.")
			return
		}
		equipe = membres
	} else {
		moi, err := services.TrouverPokemon(r.FormValue("moi"))
		if err != nil {
			retourChoix(w, r, "Je n'ai pas trouvé ton Pokémon. Essaie avec un nom ou un numéro.")
			return
		}
		equipe = []models.Pokemon{moi}

		// l'adversaire est facultatif : sans nom, on en tire un au hasard
		nom := strings.TrimSpace(r.FormValue("adversaire"))
		if nom != "" {
			lui, err := services.TrouverPokemon(nom)
			if err != nil {
				retourChoix(w, r, "Je n'ai pas trouvé le Pokémon adverse.")
				return
			}
			adversaires = []models.Pokemon{lui}
		}
	}

	if len(adversaires) == 0 {
		trouves, err := services.TrouverAdversaires(equipe, niveau)
		if err != nil {
			Erreur(w, err)
			return
		}
		adversaires = trouves
	}
	lancerCombat(w, r, services.NouveauCombat(equipe, adversaires, niveau))
}

// lancerCombat garde le combat et ouvre l'arène
func lancerCombat(w http.ResponseWriter, r *http.Request, c *models.Combat) {
	services.OublierCombat(lireCodeCombat(r)) // l'ancien ne sert plus
	ecrireCookie(w, cookieCombat, services.GarderCombat(c), 2*3600)
	http.Redirect(w, r, "/combat/jeu", http.StatusSeeOther)
}

// BoutonAttaque : une attaque avec son efficacité sur l'adversaire
type BoutonAttaque struct {
	models.Attaque
	Numero int
	Effet  string
}

// PlaceBanc : un Pokémon de l'équipe qu'on peut envoyer
type PlaceBanc struct {
	models.Combattant
	Numero   int
	EnJeu    bool
	Possible bool
}

// PageCombat : les données de la page combat.html
type PageCombat struct {
	Combat    models.Combat
	Moi       *models.Combattant
	Lui       *models.Combattant
	Attaques  []BoutonAttaque
	Banc      []PlaceBanc
	Potions   int
	Soignable bool
	Resultat  string // "gagne", "perdu", "egalite" ou vide
	Palmares  Palmares
}

// CombatJeu affiche l'arène
func CombatJeu(w http.ResponseWriter, r *http.Request) {
	combat, err := services.LireCombat(lireCodeCombat(r))
	if err != nil {
		retourChoix(w, r, "Aucun combat en cours. Choisis tes Pokémon !")
		return
	}

	camp := &combat.Camps[models.Joueur]
	page := PageCombat{
		Combat:   combat,
		Moi:      camp.EnJeu(),
		Lui:      combat.Camps[models.Adversaire].EnJeu(),
		Potions:  camp.Potions,
		Palmares: lirePalmares(r, cookiePalmaresCombat),
	}
	page.Soignable = camp.Potions > 0 && page.Moi.PV < page.Moi.PVMax

	for i, a := range page.Moi.Attaques {
		bouton := BoutonAttaque{Attaque: a, Numero: i, Effet: "Efficace"}
		mult := page.Lui.Pokemon.Multiplicateur(a.Type)
		if mult == 0 {
			bouton.Effet = "Aucun effet"
		} else if mult > 1 {
			bouton.Effet = "Super efficace"
		} else if mult < 1 {
			bouton.Effet = "Peu efficace"
		}
		page.Attaques = append(page.Attaques, bouton)
	}
	for i, m := range camp.Membres {
		page.Banc = append(page.Banc, PlaceBanc{Combattant: m, Numero: i, EnJeu: i == camp.Actif, Possible: i != camp.Actif && !m.KO()})
	}

	switch combat.Vainqueur {
	case models.Joueur:
		page.Resultat = "gagne"
	case models.Adversaire:
		page.Resultat = "perdu"
	case models.Egalite:
		page.Resultat = "egalite"
	}
	helpers.Render(w, "combat.html", page)
}

// CombatAction joue un tour (attaque, potion ou changement)
func CombatAction(w http.ResponseWriter, r *http.Request) {
	numero, err := strconv.Atoi(r.FormValue("numero"))
	if err != nil {
		numero = 0
	}
	action := models.Action{Genre: r.FormValue("genre"), Numero: numero}

	modifierEtRevenir(w, r, func(c *models.Combat) error {
		return services.JouerTour(c, action)
	})
}

// CombatAbandonner arrête le combat (ça compte comme une défaite)
func CombatAbandonner(w http.ResponseWriter, r *http.Request) {
	modifierEtRevenir(w, r, func(c *models.Combat) error {
		if c.Fini() {
			return models.ErrAction
		}
		services.Abandonner(c)
		return nil
	})
}

// modifierEtRevenir change le combat, compte la victoire et réaffiche l'arène
func modifierEtRevenir(w http.ResponseWriter, r *http.Request, modifier func(c *models.Combat) error) {
	combat, err := services.ModifierCombat(lireCodeCombat(r), modifier)
	if errors.Is(err, models.ErrPasDeCombat) {
		retourChoix(w, r, "Ce combat n'existe plus. Lances-en un nouveau !")
		return
	}
	// si l'action était impossible (double clic...), on réaffiche juste l'arène
	if err == nil && combat.Fini() && combat.Vainqueur != models.Egalite {
		p := lirePalmares(r, cookiePalmaresCombat)
		p.Ajouter(combat.Vainqueur == models.Joueur)
		ecrirePalmares(w, cookiePalmaresCombat, p)
	}
	http.Redirect(w, r, "/combat/jeu", http.StatusSeeOther)
}

// CombatRevanche recommence avec les mêmes équipes
func CombatRevanche(w http.ResponseWriter, r *http.Request) {
	ancien, err := services.LireCombat(lireCodeCombat(r))
	if err != nil {
		retourChoix(w, r, "Ce combat n'existe plus. Lances-en un nouveau !")
		return
	}
	if !ancien.Fini() {
		http.Redirect(w, r, "/combat/jeu", http.StatusSeeOther)
		return
	}
	var equipes [2][]models.Pokemon
	for i := range equipes {
		for _, m := range ancien.Camps[i].Membres {
			equipes[i] = append(equipes[i], m.Pokemon)
		}
	}
	lancerCombat(w, r, services.NouveauCombat(equipes[0], equipes[1], ancien.Niveau))
}
