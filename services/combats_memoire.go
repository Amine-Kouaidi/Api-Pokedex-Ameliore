package services

import (
	"crypto/rand"
	"sync"
	"time"

	"pokedex/models"
)

// Les combats sont gardés en mémoire. Chaque joueur a un code secret
// dans un cookie. Si on redémarre le serveur, les combats sont perdus.
const dureeCombat = 2 * time.Hour

var (
	verrouCombats sync.Mutex
	combats       = map[string]*models.Combat{}
)

// GarderCombat range un combat et donne son code
func GarderCombat(c *models.Combat) string {
	code := rand.Text() // un code impossible à deviner

	verrouCombats.Lock()
	defer verrouCombats.Unlock()

	// on jette les vieux combats pour ne pas remplir la mémoire
	for cle, vieux := range combats {
		if time.Since(vieux.ModifieLe) > dureeCombat {
			delete(combats, cle)
		}
	}
	combats[code] = c
	return code
}

// LireCombat donne une copie du combat
func LireCombat(code string) (models.Combat, error) {
	verrouCombats.Lock()
	defer verrouCombats.Unlock()
	c, ok := combats[code]
	if !ok {
		return models.Combat{}, models.ErrPasDeCombat
	}
	return c.Copie(), nil
}

// ModifierCombat applique une fonction au combat, puis donne une copie.
// Le verrou évite que deux clics jouent en même temps.
func ModifierCombat(code string, modifier func(c *models.Combat) error) (models.Combat, error) {
	verrouCombats.Lock()
	defer verrouCombats.Unlock()
	c, ok := combats[code]
	if !ok {
		return models.Combat{}, models.ErrPasDeCombat
	}
	err := modifier(c)
	if err != nil {
		return models.Combat{}, err
	}
	c.ModifieLe = time.Now()
	return c.Copie(), nil
}

// OublierCombat supprime un combat
func OublierCombat(code string) {
	verrouCombats.Lock()
	defer verrouCombats.Unlock()
	delete(combats, code)
}
