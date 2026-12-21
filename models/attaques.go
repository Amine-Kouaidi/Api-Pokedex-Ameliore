package models

// Les problèmes qu'un Pokémon peut avoir pendant un combat
const (
	StatutBrulure   = "Brûlé"
	StatutPoison    = "Empoisonné"
	StatutParalysie = "Paralysé"
)

// Attaque : une attaque utilisable en combat
type Attaque struct {
	Nom       string
	Type      string
	Puissance int
	Precision int    // en % (100 = ne rate jamais)
	Rapide    bool   // vrai = passe avant les autres attaques
	Statut    string // le problème qu'elle peut donner (vide = aucun)
}

// Tyradex ne donne pas les attaques, alors j'en ai choisi 2 par type :
// la première est sûre, la deuxième est forte mais peut rater.
// Les puissances sont simplifiées par rapport aux vrais jeux.
var nomsAttaques = map[string][2]string{
	"Normal":   {"Plaquage", "Giga Impact"},
	"Feu":      {"Lance-Flammes", "Déflagration"},
	"Eau":      {"Surf", "Hydrocanon"},
	"Plante":   {"Canon Graine", "Lance-Soleil"},
	"Électrik": {"Tonnerre", "Fatal-Foudre"},
	"Glace":    {"Laser Glace", "Blizzard"},
	"Combat":   {"Casse-Brique", "Dynamo-Poing"},
	"Poison":   {"Bomb-Beurk", "Détricanon"},
	"Sol":      {"Piétisol", "Séisme"},
	"Vol":      {"Cru-Ailes", "Rapace"},
	"Psy":      {"Psyko", "Prescience"},
	"Insecte":  {"Bourdon", "Mégacorne"},
	"Roche":    {"Éboulement", "Lame de Roc"},
	"Spectre":  {"Ball'Ombre", "Revenant"},
	"Dragon":   {"Draco-Griffe", "Draco-Météore"},
	"Ténèbres": {"Mâchouille", "Vibrobscur"},
	"Acier":    {"Luminocanon", "Queue de Fer"},
	"Fée":      {"Pouvoir Lunaire", "Câlinerie"},
}

// Le problème que chaque type peut donner
var statutsParType = map[string]string{
	"Feu":      StatutBrulure,
	"Poison":   StatutPoison,
	"Électrik": StatutParalysie,
}

// attaqueSure : bonne puissance, ne rate jamais
func attaqueSure(typ string) Attaque {
	nom := nomsAttaques[typ][0]
	if nom == "" {
		nom = "Charge" // type inconnu
	}
	return Attaque{Nom: nom, Type: typ, Puissance: 75, Precision: 100, Statut: statutsParType[typ]}
}

// attaqueForte : très puissante, mais rate 3 fois sur 10
func attaqueForte(typ string) Attaque {
	nom := nomsAttaques[typ][1]
	if nom == "" {
		nom = "Grosse charge"
	}
	return Attaque{Nom: nom, Type: typ, Puissance: 115, Precision: 70, Statut: statutsParType[typ]}
}

// Attaques donne les 4 attaques du Pokémon (elles dépendent de ses types)
func (p Pokemon) Attaques() []Attaque {
	type1 := "Normal"
	if len(p.Types) > 0 {
		type1 = p.Types[0].Name
	}

	liste := []Attaque{attaqueSure(type1), attaqueForte(type1)}

	// la 3e : son deuxième type, sinon une attaque d'un autre type
	if len(p.Types) > 1 {
		liste = append(liste, attaqueSure(p.Types[1].Name))
	} else if type1 == "Normal" {
		liste = append(liste, attaqueSure("Ténèbres")) // pour toucher les Spectres
	} else {
		liste = append(liste, attaqueSure("Normal"))
	}

	// la 4e : faible mais toujours en premier
	vive := Attaque{Nom: "Vive-Attaque", Type: "Normal", Puissance: 40, Precision: 100, Rapide: true}
	return append(liste, vive)
}

// ALeType dit si le Pokémon a ce type
func (p Pokemon) ALeType(nom string) bool {
	for _, t := range p.Types {
		if t.Name == nom {
			return true
		}
	}
	return false
}
