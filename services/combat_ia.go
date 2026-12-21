package services

import "pokedex/models"

// choisirAction décide ce que fait un camp joué par l'ordinateur
func choisirAction(c *models.Combat, camp int) models.Action {
	moi := c.Camps[camp].EnJeu()
	cible := c.Camps[1-camp].EnJeu()

	auHasard := models.Action{Genre: "attaque", Numero: tirer(len(moi.Attaques))}
	if c.Niveau == models.NiveauFacile {
		return auHasard
	}

	numero, degats := meilleureAttaque(moi, cible)

	// une potion s'il va mal et qu'il ne peut pas gagner tout de suite
	potion := models.Action{Genre: "potion"}
	if moi.Pourcent() < 30 && degats < float64(cible.PV) && actionPossible(c, camp, potion) {
		return potion
	}

	if c.Niveau == models.NiveauNormal && hasard() < 0.25 {
		return auHasard // il se trompe parfois
	}

	// en difficile, il change si son Pokémon ne fait presque rien
	if c.Niveau == models.NiveauDifficile && degats < float64(cible.PVMax)/8 {
		autre := meilleurRemplacant(c, camp)
		changement := models.Action{Genre: "changer", Numero: autre}
		if actionPossible(c, camp, changement) {
			_, mieux := meilleureAttaque(&c.Camps[camp].Membres[autre], cible)
			if mieux > degats*2 {
				return changement
			}
		}
	}
	return models.Action{Genre: "attaque", Numero: numero}
}

// meilleureAttaque donne l'attaque la plus utile et ses dégâts moyens
func meilleureAttaque(moi, cible *models.Combattant) (int, float64) {
	meilleure, max := 0, -1.0
	for i, a := range moi.Attaques {
		degats := degatsMoyens(moi, cible, a)
		if degats > float64(cible.PV) {
			degats = float64(cible.PV) // pas besoin de taper plus fort
		}
		degats = degats * float64(a.Precision) / 100
		if degats > max {
			meilleure, max = i, degats
		}
	}
	return meilleure, max
}

// meilleurRemplacant cherche le Pokémon qui fera le plus de dégâts
// (donne -1 s'il n'y a personne)
func meilleurRemplacant(c *models.Combat, camp int) int {
	cible := c.Camps[1-camp].EnJeu()
	choix, max := -1, -1.0
	for i := range c.Camps[camp].Membres {
		m := &c.Camps[camp].Membres[i]
		if m.KO() || i == c.Camps[camp].Actif {
			continue
		}
		_, degats := meilleureAttaque(m, cible)
		if degats > max {
			choix, max = i, degats
		}
	}
	return choix
}

// tirer donne un nombre au hasard entre 0 et n-1
func tirer(n int) int {
	i := int(hasard() * float64(n))
	if i >= n {
		i = n - 1
	}
	return i
}

// SimulerDuel fait beaucoup de combats et donne les victoires de A en %
func SimulerDuel(a, b models.Pokemon, nombre int) int {
	points := 0
	for i := 0; i < nombre; i++ {
		c := NouveauCombat([]models.Pokemon{a}, []models.Pokemon{b}, models.NiveauDifficile)
		for !c.Fini() {
			faireTour(c, choisirAction(c, models.Joueur), choisirAction(c, models.Adversaire))
		}
		if c.Vainqueur == models.Joueur {
			points += 2
		}
		if c.Vainqueur == models.Egalite {
			points++
		}
	}
	return points * 100 / (2 * nombre)
}

// TrouverAdversaires choisit des Pokémon de force proche selon le niveau
func TrouverAdversaires(equipe []models.Pokemon, niveau string) ([]models.Pokemon, error) {
	liste, err := GetAll()
	if err != nil {
		return nil, err
	}

	// facile : un peu plus faibles, difficile : un peu plus forts
	decalage := 0
	if niveau == models.NiveauFacile {
		decalage = -80
	}
	if niveau == models.NiveauDifficile {
		decalage = 50
	}

	pris := map[int]bool{}
	for _, p := range equipe {
		pris[p.ID] = true
	}

	var adversaires []models.Pokemon
	for _, p := range equipe {
		but := p.Total() + decalage
		// on élargit la recherche jusqu'à trouver quelqu'un
		for ecart := 40; ecart <= 1000; ecart += 40 {
			var possibles []models.Pokemon
			for _, autre := range liste {
				t := autre.Total()
				if t > 0 && !pris[autre.ID] && t >= but-ecart && t <= but+ecart {
					possibles = append(possibles, autre)
				}
			}
			if len(possibles) > 0 {
				choisi := possibles[tirer(len(possibles))]
				pris[choisi.ID] = true
				adversaires = append(adversaires, choisi)
				break
			}
		}
	}
	if len(adversaires) == 0 {
		return nil, models.ErrNotFound
	}
	return adversaires, nil
}
