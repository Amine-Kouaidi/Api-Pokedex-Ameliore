package routes

import (
	"log"
	"net/http"
	"time"

	"pokedex/controllers"
)

// New crée toutes les routes du site
func New() http.Handler {
	mux := http.NewServeMux()

	// les pages
	mux.HandleFunc("GET /{$}", controllers.Home)
	mux.HandleFunc("GET /pokemon", controllers.List)
	mux.HandleFunc("GET /pokemon/{id}", controllers.Detail)
	mux.HandleFunc("GET /hasard", controllers.Aleatoire)
	mux.HandleFunc("GET /comparer", controllers.Comparer)
	mux.HandleFunc("GET /classements", controllers.Classements)
	mux.HandleFunc("GET /stats", controllers.Statistiques)

	// l'équipe (les actions sont en POST)
	mux.HandleFunc("GET /equipe", controllers.Equipe)
	mux.HandleFunc("POST /equipe/ajouter", controllers.EquipeAjouter)
	mux.HandleFunc("POST /equipe/retirer", controllers.EquipeRetirer)
	mux.HandleFunc("POST /equipe/vider", controllers.EquipeVider)
	mux.HandleFunc("POST /equipe/hasard", controllers.EquipeHasard)

	// les combats
	mux.HandleFunc("GET /combat", controllers.CombatChoix)
	mux.HandleFunc("GET /combat/jeu", controllers.CombatJeu)
	mux.HandleFunc("POST /combat/commencer", controllers.CombatCommencer)
	mux.HandleFunc("POST /combat/action", controllers.CombatAction)
	mux.HandleFunc("POST /combat/abandonner", controllers.CombatAbandonner)
	mux.HandleFunc("POST /combat/revanche", controllers.CombatRevanche)

	// le quiz
	mux.HandleFunc("GET /quiz", controllers.Quiz)
	mux.HandleFunc("POST /quiz", controllers.QuizRepondre)

	// l'API en JSON
	mux.HandleFunc("GET /api/pokemon", controllers.ApiListe)
	mux.HandleFunc("GET /api/pokemon/{id}", controllers.ApiPokemon)
	mux.HandleFunc("GET /api/suggestions", controllers.ApiSuggestions)

	// les fichiers CSS et JS
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("assets"))))

	// toutes les autres adresses : page 404
	mux.HandleFunc("/", controllers.NotFound)

	return journal(mux)
}

// journal écrit dans le terminal chaque page demandée et le temps mis
func journal(suite http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		debut := time.Now()
		// si une page plante, le serveur continue et on affiche une erreur
		defer func() {
			if panique := recover(); panique != nil {
				log.Println("PANIQUE", r.URL.Path, ":", panique)
				http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
			}
		}()
		suite.ServeHTTP(w, r)
		log.Println(r.Method, r.URL.RequestURI(), time.Since(debut))
	})
}
