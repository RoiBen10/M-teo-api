// FR05 – CampusLink : serveur web Go.
//
// Le backend appelle l'API météo, prépare les données,
// puis les templates HTML (html/template) génèrent les pages.
//
// Lancer : go run .
// Puis ouvrir http://localhost:8080
//
// Variable optionnelle : API_METEO=http://localhost:8081 go run .
package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	baseAPI := os.Getenv("API_METEO")
	if baseAPI == "" {
		baseAPI = "https://api.open-meteo.com"
	}

	app := &App{baseAPI: baseAPI, pages: chargerTemplates()}

	mux := http.NewServeMux()

	// Fichiers statiques (CSS).
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Routes de l'application.
	mux.HandleFunc("GET /{$}", app.accueil) // {$} : uniquement "/" exact
	mux.HandleFunc("GET /meteo", app.meteo)
	mux.HandleFunc("GET /salles", app.listeSalles)
	mux.HandleFunc("GET /salles/{code}", app.detailSalle)

	// Tout le reste : page 404.
	mux.HandleFunc("/", app.introuvable)

	adresse := ":8080"
	log.Println("Serveur lancé sur http://localhost"+adresse, "– API météo :", baseAPI)
	log.Fatal(http.ListenAndServe(adresse, journaliser(mux)))
}

// journaliser affiche chaque requête reçue dans le terminal : méthode + chemin.
func journaliser(suivant http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.Method, r.URL.RequestURI())
		suivant.ServeHTTP(w, r)
	})
}
