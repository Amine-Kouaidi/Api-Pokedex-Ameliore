package services

import (
	"math/rand"
	"strconv"
	"time"

	"pokedex/models"
)

// Les règles du combat
const (
	soinPotion     = 80  // PV rendus par une potion
	maxTours       = 100 // après, on arrête le combat
	chanceCritique = 0.06
	chanceStatut   = 0.2
	bonusMemeType  = 1.5 // une attaque du même type que le Pokémon fait plus mal
)

// hasard donne un nombre entre 0 et 1 (les tests le remplacent)
var hasard = rand.Float64

// NouveauCombat prépare un combat entre deux équipes
func NouveauCombat(joueur, adversaire []models.Pokemon, niveau string) *models.Combat {
	c := &models.Combat{Niveau: niveau, Vainqueur: models.EnCours, ModifieLe: time.Now()}
	c.Camps[models.Joueur] = nouveauCamp("Toi", joueur, 2)

	potions := 1
	if niveau == models.NiveauFacile {
		potions = 0
	}
	if niveau == models.NiveauDifficile {
		potions = 2
	}
	c.Camps[models.Adversaire] = nouveauCamp("Adversaire", adversaire, potions)
	return c
}

func nouveauCamp(nom string, equipe []models.Pokemon, potions int) models.Camp {
	camp := models.Camp{Nom: nom, Potions: potions}
	for _, p := range equipe {
		camp.Membres = append(camp.Membres, models.NouveauCombattant(p))
	}
	return camp
}

// JouerTour fait l'action du joueur, puis celle de l'adversaire
func JouerTour(c *models.Combat, action models.Action) error {
	if c.Fini() || !actionPossible(c, models.Joueur, action) {
		return models.ErrAction
	}
	c.Dernier = nil

	// son Pokémon est KO : il envoie le suivant et l'adversaire attend
	if c.ARemplacer {
		changer(c, models.Joueur, action.Numero)
		c.ARemplacer = false
		return nil
	}

	faireTour(c, action, choisirAction(c, models.Adversaire))

	if !c.Fini() && c.Camps[models.Joueur].EnJeu().KO() {
		c.ARemplacer = true
	}
	return nil
}

// Abandonner donne la victoire à l'adversaire
func Abandonner(c *models.Combat) {
	if c.Fini() {
		return
	}
	c.Dernier = nil
	c.ARemplacer = false
	c.Vainqueur = models.Adversaire
	dire(c, "Tu abandonnes le combat.")
}

// actionPossible vérifie que l'action est autorisée
func actionPossible(c *models.Combat, camp int, a models.Action) bool {
	equipe := &c.Camps[camp]
	if c.ARemplacer && a.Genre != "changer" {
		return false
	}
	switch a.Genre {
	case "attaque":
		return a.Numero >= 0 && a.Numero < len(equipe.EnJeu().Attaques)
	case "potion":
		return equipe.Potions > 0 && equipe.EnJeu().PV < equipe.EnJeu().PVMax
	case "changer":
		if a.Numero < 0 || a.Numero >= len(equipe.Membres) || a.Numero == equipe.Actif {
			return false
		}
		return !equipe.Membres[a.Numero].KO()
	}
	return false
}

// faireTour joue un tour complet
func faireTour(c *models.Combat, aJoueur, aAdversaire models.Action) {
	c.Tour++
	actions := [2]models.Action{aJoueur, aAdversaire}

	// 1. les potions et les changements passent avant les attaques
	for camp, a := range actions {
		if a.Genre == "potion" {
			soigner(c, camp)
		}
		if a.Genre == "changer" {
			changer(c, camp, a.Numero)
		}
	}

	// 2. les attaques, le plus rapide en premier
	premier := quiCommence(c, actions)
	for _, camp := range []int{premier, 1 - premier} {
		if actions[camp].Genre == "attaque" && !c.Fini() && !c.Camps[camp].EnJeu().KO() {
			attaquer(c, camp, actions[camp].Numero)
		}
	}

	// 3. la brûlure et le poison font mal à la fin du tour
	for _, camp := range []int{premier, 1 - premier} {
		if !c.Fini() {
			degatsDuStatut(c, camp)
		}
	}

	// 4. l'adversaire remplace son Pokémon KO
	if !c.Fini() && c.Camps[models.Adversaire].EnJeu().KO() {
		changer(c, models.Adversaire, meilleurRemplacant(c, models.Adversaire))
	}

	// 5. un combat trop long s'arrête
	if !c.Fini() && c.Tour >= maxTours {
		finirAuxPV(c)
	}
}

// quiCommence donne le camp qui attaque en premier
func quiCommence(c *models.Combat, actions [2]models.Action) int {
	var rapide [2]bool
	var vitesse [2]int
	for camp := range actions {
		combattant := c.Camps[camp].EnJeu()
		if actions[camp].Genre == "attaque" {
			rapide[camp] = combattant.Attaques[actions[camp].Numero].Rapide
		}
		vitesse[camp] = combattant.Pokemon.Stats.Vit
		if combattant.Statut == models.StatutParalysie {
			vitesse[camp] /= 2
		}
	}

	if rapide[0] != rapide[1] {
		if rapide[0] {
			return 0
		}
		return 1
	}
	if vitesse[0] != vitesse[1] {
		if vitesse[0] > vitesse[1] {
			return 0
		}
		return 1
	}
	// même vitesse : pile ou face
	if hasard() < 0.5 {
		return 0
	}
	return 1
}

// degatsMoyens calcule les dégâts sans la chance
func degatsMoyens(attaquant, cible *models.Combattant, a models.Attaque) float64 {
	// il utilise sa meilleure stat : attaque ou attaque spéciale
	force, defense := attaquant.Pokemon.Stats.Atk, cible.Pokemon.Stats.Def
	physique := true
	if attaquant.Pokemon.Stats.SpeAtk > force {
		force, defense = attaquant.Pokemon.Stats.SpeAtk, cible.Pokemon.Stats.SpeDef
		physique = false
	}

	// c'est la formule des jeux Pokémon au niveau 50
	degats := 22*float64(a.Puissance)*float64(force+5)/float64(defense+5)/50 + 2
	if attaquant.Pokemon.ALeType(a.Type) {
		degats *= bonusMemeType
	}
	if physique && attaquant.Statut == models.StatutBrulure {
		degats /= 2
	}
	return degats * cible.Pokemon.Multiplicateur(a.Type)
}

// attaquer fait une attaque
func attaquer(c *models.Combat, camp, numero int) {
	moi := c.Camps[camp].EnJeu()
	cible := c.Camps[1-camp].EnJeu()
	a := moi.Attaques[numero]
	nom := nomDe(c, camp)

	if moi.Statut == models.StatutParalysie && hasard() < 0.25 {
		dire(c, nom+" est paralysé, il ne peut pas bouger !")
		return
	}

	ajouter(c, camp, "attaque", nom+" utilise "+a.Nom+" !")

	if hasard()*100 >= float64(a.Precision) {
		dire(c, "Mais l'attaque rate !")
		return
	}
	mult := cible.Pokemon.Multiplicateur(a.Type)
	if mult == 0 {
		dire(c, "Ça n'a aucun effet sur "+nomDe(c, 1-camp)+".")
		return
	}

	degats := degatsMoyens(moi, cible, a)
	degats *= 0.85 + hasard()*0.15
	critique := hasard() < chanceCritique
	if critique {
		degats *= 1.5
	}
	perdus := int(degats)
	if perdus < 1 {
		perdus = 1
	}
	if perdus > cible.PV {
		perdus = cible.PV
	}
	cible.PV -= perdus

	texte := nomDe(c, 1-camp) + " perd " + strconv.Itoa(perdus) + " PV."
	if critique {
		texte += " Coup critique !"
	}
	if mult > 1 {
		texte += " C'est super efficace !"
	}
	if mult < 1 {
		texte += " Ce n'est pas très efficace…"
	}
	ajouter(c, 1-camp, "coup", texte)

	if cible.KO() {
		mettreKO(c, 1-camp)
		return
	}
	if a.Statut != "" && cible.Statut == "" && !immunise(cible.Pokemon, a.Statut) && hasard() < chanceStatut {
		cible.Statut = a.Statut
		dire(c, nomDe(c, 1-camp)+" est maintenant "+motStatut(a.Statut)+" !")
	}
}

// immunise : un Pokémon Feu ne brûle pas, etc.
func immunise(p models.Pokemon, statut string) bool {
	switch statut {
	case models.StatutBrulure:
		return p.ALeType("Feu")
	case models.StatutPoison:
		return p.ALeType("Poison") || p.ALeType("Acier")
	case models.StatutParalysie:
		return p.ALeType("Électrik")
	}
	return false
}

func motStatut(statut string) string {
	switch statut {
	case models.StatutBrulure:
		return "brûlé"
	case models.StatutPoison:
		return "empoisonné"
	}
	return "paralysé"
}

// degatsDuStatut enlève des PV à cause de la brûlure ou du poison
func degatsDuStatut(c *models.Combat, camp int) {
	moi := c.Camps[camp].EnJeu()
	if moi.KO() {
		return
	}
	perdus := 0
	if moi.Statut == models.StatutBrulure {
		perdus = moi.PVMax / 16
	}
	if moi.Statut == models.StatutPoison {
		perdus = moi.PVMax / 8
	}
	if perdus == 0 {
		return
	}
	if perdus > moi.PV {
		perdus = moi.PV
	}
	moi.PV -= perdus
	ajouter(c, camp, "coup", nomDe(c, camp)+" est "+motStatut(moi.Statut)+" et perd "+strconv.Itoa(perdus)+" PV.")
	if moi.KO() {
		mettreKO(c, camp)
	}
}

// mettreKO annonce le KO et regarde si le combat est fini
func mettreKO(c *models.Combat, camp int) {
	ajouter(c, camp, "ko", nomDe(c, camp)+" est KO !")
	if c.Camps[camp].Vivants() == 0 {
		c.Vainqueur = 1 - camp
	}
}

// soigner utilise une potion (elle enlève aussi la brûlure, le poison...)
func soigner(c *models.Combat, camp int) {
	moi := c.Camps[camp].EnJeu()
	c.Camps[camp].Potions--
	avant := moi.PV
	moi.PV += soinPotion
	if moi.PV > moi.PVMax {
		moi.PV = moi.PVMax
	}
	moi.Statut = ""
	ajouter(c, camp, "soin", nomDe(c, camp)+" boit une potion et récupère "+strconv.Itoa(moi.PV-avant)+" PV.")
}

// changer envoie un autre Pokémon
func changer(c *models.Combat, camp, numero int) {
	c.Camps[camp].Actif = numero
	nom := c.Camps[camp].EnJeu().Pokemon.Name.Fr
	if camp == models.Joueur {
		ajouter(c, camp, "change", nom+", à toi !")
	} else {
		ajouter(c, camp, "change", "L'adversaire envoie "+nom+" !")
	}
}

// finirAuxPV : celui à qui il reste le plus de PV (en %) gagne
func finirAuxPV(c *models.Combat) {
	var points [2]int
	for camp := range c.Camps {
		for _, m := range c.Camps[camp].Membres {
			points[camp] += m.Pourcent()
		}
	}
	c.Vainqueur = models.Egalite
	if points[0] > points[1] {
		c.Vainqueur = models.Joueur
	}
	if points[1] > points[0] {
		c.Vainqueur = models.Adversaire
	}
	dire(c, "Le combat est trop long, l'arbitre compte les PV.")
}

// nomDe donne le nom à afficher ("Pikachu" ou "Pikachu adverse")
func nomDe(c *models.Combat, camp int) string {
	nom := c.Camps[camp].EnJeu().Pokemon.Name.Fr
	if camp == models.Adversaire {
		return nom + " adverse"
	}
	return nom
}

// dire ajoute juste un texte
func dire(c *models.Combat, texte string) {
	ajouter(c, models.EnCours, "", texte)
}

// ajouter enregistre un événement (camp = -1 si personne n'est concerné)
func ajouter(c *models.Combat, camp int, effet, texte string) {
	e := models.Evenement{Texte: texte, Effet: effet, Camp: camp}
	if camp >= 0 {
		moi := c.Camps[camp].EnJeu()
		e.PV, e.PVMax, e.Pourcent = moi.PV, moi.PVMax, moi.Pourcent()
		e.Nom, e.Image = moi.Pokemon.Name.Fr, moi.Pokemon.Sprites.Regular
	}
	c.Dernier = append(c.Dernier, e)
	c.Journal = append([]string{texte}, c.Journal...)
}
