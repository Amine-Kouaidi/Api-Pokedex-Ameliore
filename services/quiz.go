package services

import "pokedex/models"

// QuestionQuiz : un Pokémon à deviner et 4 réponses possibles
type QuestionQuiz struct {
	Reponse models.Pokemon
	Choix   []models.Pokemon
}

// NouvelleQuestion prépare une question (generation 0 = toutes)
func NouvelleQuestion(generation int) (QuestionQuiz, error) {
	liste, err := GetAll()
	if err != nil {
		return QuestionQuiz{}, err
	}

	var possibles []models.Pokemon
	for _, p := range liste {
		if generation == 0 || p.Generation == generation {
			possibles = append(possibles, p)
		}
	}
	if len(possibles) < 4 {
		return QuestionQuiz{}, models.ErrBadRequest
	}

	// on tire 4 Pokémon différents
	q := QuestionQuiz{}
	for len(q.Choix) < 4 {
		i := tirer(len(possibles))
		q.Choix = append(q.Choix, possibles[i])
		possibles = append(possibles[:i], possibles[i+1:]...)
	}
	q.Reponse = q.Choix[tirer(4)]
	return q, nil
}
