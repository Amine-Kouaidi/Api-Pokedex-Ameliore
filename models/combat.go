package models

import "time"

// Les deux camps d'un combat
const (
	Joueur     = 0
	Adversaire = 1
)

// La valeur de Vainqueur quand personne n'a gagné
const (
	EnCours = -1
	Egalite = 2
)

// Les niveaux de difficulté
const (
	NiveauFacile    = "facile"
	NiveauNormal    = "normal"
	NiveauDifficile = "difficile"
)

// Combattant : un Pokémon pendant un combat
type Combattant struct {
	Pokemon  Pokemon
	PV       int
	PVMax    int
	Statut   string // Brûlé, Empoisonné, Paralysé ou vide
	Attaques []Attaque
}

// NouveauCombattant prépare un Pokémon pour le combat (comme au niveau 50)
func NouveauCombattant(p Pokemon) Combattant {
	pv := p.Stats.HP + 60
	return Combattant{Pokemon: p, PV: pv, PVMax: pv, Attaques: p.Attaques()}
}

// KO dit s'il ne peut plus se battre
func (c Combattant) KO() bool {
	return c.PV <= 0
}

// Pourcent donne les PV restants en %
func (c Combattant) Pourcent() int {
	if c.PV <= 0 || c.PVMax <= 0 {
		return 0
	}
	pourcent := c.PV * 100 / c.PVMax
	if pourcent == 0 {
		return 1 // encore en vie : on montre un petit bout de barre
	}
	return pourcent
}

// Camp : une équipe pendant le combat
type Camp struct {
	Nom     string
	Membres []Combattant
	Actif   int // la position de celui qui se bat
	Potions int
}

// EnJeu donne le Pokémon qui se bat
func (c *Camp) EnJeu() *Combattant {
	return &c.Membres[c.Actif]
}

// Vivants compte les Pokémon encore debout
func (c *Camp) Vivants() int {
	n := 0
	for _, m := range c.Membres {
		if !m.KO() {
			n++
		}
	}
	return n
}

// Action : ce qu'un camp fait pendant un tour
type Action struct {
	Genre  string // "attaque", "potion" ou "changer"
	Numero int    // numéro de l'attaque ou du Pokémon
}

// Evenement : une chose qui arrive pendant le tour (sert au texte et aux animations)
type Evenement struct {
	Texte    string
	Effet    string // "attaque", "coup", "soin", "ko", "change" ou vide
	Camp     int    // le camp concerné
	PV       int
	PVMax    int
	Pourcent int
	Nom      string
	Image    string
}

// Combat : tout l'état d'un combat
type Combat struct {
	Camps      [2]Camp
	Niveau     string
	Tour       int
	Vainqueur  int  // EnCours, Joueur, Adversaire ou Egalite
	ARemplacer bool // vrai si le joueur doit choisir un autre Pokémon
	Dernier    []Evenement
	Journal    []string // tout le texte, le plus récent en premier
	ModifieLe  time.Time
}

// Fini dit si le combat est terminé
func (c *Combat) Fini() bool {
	return c.Vainqueur != EnCours
}

// Copie fait une vraie copie (pour l'afficher sans gêner les autres requêtes)
func (c *Combat) Copie() Combat {
	copie := *c
	for i := range copie.Camps {
		copie.Camps[i].Membres = append([]Combattant{}, c.Camps[i].Membres...)
	}
	copie.Dernier = append([]Evenement{}, c.Dernier...)
	copie.Journal = append([]string{}, c.Journal...)
	return copie
}
