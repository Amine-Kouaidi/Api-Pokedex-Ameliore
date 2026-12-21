package controllers

import (
	"net/http"
	"strconv"

	"pokedex/helpers"
	"pokedex/models"
	"pokedex/services"
)

const cookieQuiz = "quiz"

// PageQuiz : les données de la page quiz.html
type PageQuiz struct {
	Question    services.QuestionQuiz
	Generation  int
	Generations []int
	Palmares    Palmares

	// après une réponse
	Repondu bool
	Juste   bool
	Reponse *models.Pokemon
}

// Quiz affiche une question, ou la correction si on vient de répondre
func Quiz(w http.ResponseWriter, r *http.Request) {
	options, err := services.GetOptions()
	if err != nil {
		Erreur(w, err)
		return
	}
	page := PageQuiz{
		Generation:  lireEntier(r.URL.Query(), "gen"),
		Generations: options.Generations,
		Palmares:    lirePalmares(r, cookieQuiz),
	}

	// la correction : /quiz?reponse=25&choix=26
	reponse := lireEntier(r.URL.Query(), "reponse")
	if reponse > 0 {
		p, err := services.GetPokemonRapide(reponse)
		if err != nil {
			Erreur(w, err)
			return
		}
		page.Repondu = true
		page.Reponse = &p
		page.Juste = lireEntier(r.URL.Query(), "choix") == reponse
		helpers.Render(w, "quiz.html", page)
		return
	}

	page.Question, err = services.NouvelleQuestion(page.Generation)
	if err != nil {
		Erreur(w, err)
		return
	}
	helpers.Render(w, "quiz.html", page)
}

// QuizRepondre compte le point puis montre la correction
func QuizRepondre(w http.ResponseWriter, r *http.Request) {
	reponse, err1 := strconv.Atoi(r.FormValue("reponse"))
	choix, err2 := strconv.Atoi(r.FormValue("choix"))
	if err1 != nil || err2 != nil {
		Erreur(w, models.ErrBadRequest)
		return
	}
	p := lirePalmares(r, cookieQuiz)
	p.Ajouter(reponse == choix)
	ecrirePalmares(w, cookieQuiz, p)

	adresse := "/quiz?reponse=" + strconv.Itoa(reponse) + "&choix=" + strconv.Itoa(choix)
	gen, err := strconv.Atoi(r.FormValue("gen"))
	if err == nil && gen > 0 {
		adresse += "&gen=" + strconv.Itoa(gen)
	}
	http.Redirect(w, r, adresse, http.StatusSeeOther)
}
