package controllers

import (
	"net/http"
	"strconv"
	"strings"
)

// ecrireCookie sauve un texte chez le visiteur
func ecrireCookie(w http.ResponseWriter, nom, valeur string, secondes int) {
	http.SetCookie(w, &http.Cookie{
		Name:     nom,
		Value:    valeur,
		Path:     "/",
		MaxAge:   secondes,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

const trenteJours = 30 * 24 * 3600

// Palmares : les victoires d'un visiteur (combats ou quiz)
type Palmares struct {
	Gagnes int
	Perdus int
	Serie  int // victoires d'affilée
	Record int // la meilleure série
}

// Ajouter compte une partie de plus
func (p *Palmares) Ajouter(gagne bool) {
	if !gagne {
		p.Perdus++
		p.Serie = 0
		return
	}
	p.Gagnes++
	p.Serie++
	if p.Serie > p.Record {
		p.Record = p.Serie
	}
}

// lirePalmares lit un cookie comme "5-2-3-4"
func lirePalmares(r *http.Request, nom string) Palmares {
	cookie, err := r.Cookie(nom)
	if err != nil {
		return Palmares{}
	}
	morceaux := strings.Split(cookie.Value, "-")
	if len(morceaux) != 4 {
		return Palmares{}
	}
	var n [4]int
	for i, morceau := range morceaux {
		n[i], err = strconv.Atoi(morceau)
		if err != nil {
			return Palmares{}
		}
	}
	return Palmares{Gagnes: n[0], Perdus: n[1], Serie: n[2], Record: n[3]}
}

func ecrirePalmares(w http.ResponseWriter, nom string, p Palmares) {
	nombres := []string{strconv.Itoa(p.Gagnes), strconv.Itoa(p.Perdus), strconv.Itoa(p.Serie), strconv.Itoa(p.Record)}
	ecrireCookie(w, nom, strings.Join(nombres, "-"), trenteJours)
}
