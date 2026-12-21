package services

import (
	"testing"

	"pokedex/models"
)

// fixerHasard remplace le hasard pour avoir toujours le même résultat
func fixerHasard(t *testing.T, valeur float64) {
	ancien := hasard
	hasard = func() float64 { return valeur }
	t.Cleanup(func() { hasard = ancien })
}

func combattantTest(id int, typ string, vitesse int, resistances ...models.Resistance) models.Pokemon {
	return models.Pokemon{
		ID: id, Name: models.Name{Fr: typ}, Types: []models.Type{{Name: typ}}, Resistances: resistances,
		Stats: models.Stats{HP: 80, Atk: 80, Def: 80, SpeAtk: 70, SpeDef: 80, Vit: vitesse},
	}
}

func TestEfficacite(t *testing.T) {
	feu := models.NouveauCombattant(combattantTest(1, "Feu", 50))
	plante := models.NouveauCombattant(combattantTest(2, "Plante", 50, models.Resistance{Name: "Feu", Multiplier: 2}))
	eau := models.NouveauCombattant(combattantTest(3, "Eau", 50, models.Resistance{Name: "Feu", Multiplier: 0.5}))

	a := feu.Attaques[0]
	if degatsMoyens(&feu, &plante, a) != 4*degatsMoyens(&feu, &eau, a) {
		t.Error("x2 doit faire 4 fois plus mal que x0.5")
	}
	avant := degatsMoyens(&feu, &plante, a)
	feu.Statut = models.StatutBrulure
	if degatsMoyens(&feu, &plante, a) != avant/2 {
		t.Error("la brûlure doit diviser les dégâts physiques par 2")
	}
}

func TestOrdreDuTour(t *testing.T) {
	fixerHasard(t, 0.5)
	c := NouveauCombat([]models.Pokemon{combattantTest(1, "Eau", 10)}, []models.Pokemon{combattantTest(2, "Eau", 100)}, models.NiveauNormal)
	normale := models.Action{Genre: "attaque", Numero: 0}
	vive := models.Action{Genre: "attaque", Numero: 3}

	if quiCommence(c, [2]models.Action{normale, normale}) != models.Adversaire {
		t.Error("le plus rapide doit commencer")
	}
	if quiCommence(c, [2]models.Action{vive, normale}) != models.Joueur {
		t.Error("Vive-Attaque doit passer en premier")
	}
}

func TestPotion(t *testing.T) {
	fixerHasard(t, 0.5)
	c := NouveauCombat([]models.Pokemon{combattantTest(1, "Eau", 10)}, []models.Pokemon{combattantTest(2, "Eau", 100)}, models.NiveauNormal)
	potion := models.Action{Genre: "potion"}

	if JouerTour(c, potion) != models.ErrAction {
		t.Error("pas de potion quand les PV sont au maximum")
	}
	moi := c.Camps[0].EnJeu()
	moi.PV, moi.Statut = 50, models.StatutPoison
	soigner(c, 0)
	if moi.PV != 130 || moi.Statut != "" || c.Camps[0].Potions != 1 {
		t.Errorf("après la potion : %d PV, statut %q, %d potion", moi.PV, moi.Statut, c.Camps[0].Potions)
	}
}

func TestKOEtRemplacement(t *testing.T) {
	fixerHasard(t, 0.5)
	equipe := []models.Pokemon{combattantTest(1, "Eau", 10), combattantTest(2, "Feu", 10)}
	c := NouveauCombat(equipe, []models.Pokemon{combattantTest(3, "Eau", 100)}, models.NiveauDifficile)
	c.Camps[0].EnJeu().PV = 1

	attaque := models.Action{Genre: "attaque", Numero: 0}
	if err := JouerTour(c, attaque); err != nil {
		t.Fatal(err)
	}
	if !c.ARemplacer || c.Fini() {
		t.Fatal("il faut choisir un autre Pokémon")
	}
	if JouerTour(c, attaque) != models.ErrAction {
		t.Error("un Pokémon KO ne peut pas attaquer")
	}
	if JouerTour(c, models.Action{Genre: "changer", Numero: 0}) != models.ErrAction {
		t.Error("on ne peut pas renvoyer celui qui est KO")
	}
	if err := JouerTour(c, models.Action{Genre: "changer", Numero: 1}); err != nil {
		t.Fatal(err)
	}
	if c.ARemplacer || c.Camps[0].Actif != 1 {
		t.Error("le deuxième Pokémon doit être au combat")
	}

	c.Camps[0].EnJeu().PV = 1
	JouerTour(c, attaque)
	if c.Vainqueur != models.Adversaire {
		t.Error("plus personne debout = défaite")
	}
}

func TestActionsInterdites(t *testing.T) {
	c := NouveauCombat([]models.Pokemon{combattantTest(1, "Eau", 10)}, []models.Pokemon{combattantTest(2, "Eau", 100)}, models.NiveauNormal)
	interdites := []models.Action{
		{Genre: "attaque", Numero: -1}, {Genre: "attaque", Numero: 4},
		{Genre: "changer", Numero: 0}, {Genre: "changer", Numero: 9}, {Genre: "triche"},
	}
	for _, a := range interdites {
		if JouerTour(c, a) != models.ErrAction {
			t.Errorf("%+v devrait être refusé", a)
		}
	}
	if c.Tour != 0 {
		t.Error("une action refusée ne compte pas comme un tour")
	}
}

// deux Pokémon qui ne peuvent pas se toucher : le combat doit quand même finir
func TestCombatSansFin(t *testing.T) {
	var immunise []models.Resistance
	for _, typ := range []string{"Normal", "Ténèbres"} {
		immunise = append(immunise, models.Resistance{Name: typ, Multiplier: 0})
	}
	p := combattantTest(1, "Normal", 50, immunise...)
	if chance := SimulerDuel(p, p, 3); chance != 50 {
		t.Errorf("égalité attendue (50), trouvé %d", chance)
	}
}

// beaucoup de combats au hasard : les PV doivent rester corrects
func TestCombatsAuHasard(t *testing.T) {
	types := []string{"Feu", "Poison", "Électrik", "Normal"}
	for i := 0; i < 300; i++ {
		var a, b []models.Pokemon
		for j := 0; j < 3; j++ {
			a = append(a, combattantTest(j, types[tirer(4)], tirer(150)))
			b = append(b, combattantTest(j+10, types[tirer(4)], tirer(150)))
		}
		niveau := []string{models.NiveauFacile, models.NiveauNormal, models.NiveauDifficile}[i%3]
		c := NouveauCombat(a, b, niveau)
		for n := 0; !c.Fini(); n++ {
			if n > 1000 {
				t.Fatal("combat sans fin")
			}
			action := models.Action{Genre: []string{"attaque", "potion", "changer"}[tirer(3)], Numero: tirer(4)}
			JouerTour(c, action) // les actions interdites sont juste refusées
			for _, camp := range c.Camps {
				for _, m := range camp.Membres {
					if m.PV < 0 || m.PV > m.PVMax || camp.Potions < 0 {
						t.Fatalf("état impossible : %d/%d PV, %d potions", m.PV, m.PVMax, camp.Potions)
					}
				}
			}
		}
		if c.Vainqueur != models.Egalite && c.Camps[1-c.Vainqueur].Vivants() != 0 && c.Tour < maxTours {
			t.Fatal("le perdant a encore des Pokémon")
		}
	}
}

func TestCombatsEnMemoire(t *testing.T) {
	c := NouveauCombat([]models.Pokemon{combattantTest(1, "Eau", 10)}, []models.Pokemon{combattantTest(2, "Eau", 100)}, models.NiveauNormal)
	code := GarderCombat(c)
	copie, err := LireCombat(code)
	if err != nil {
		t.Fatal(err)
	}
	copie.Camps[0].Membres[0].PV = 1
	if c.Camps[0].Membres[0].PV == 1 {
		t.Error("changer la copie ne doit pas changer le vrai combat")
	}
	OublierCombat(code)
	if _, err := LireCombat(code); err != models.ErrPasDeCombat {
		t.Error("le combat doit être oublié")
	}
}
