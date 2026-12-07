// FR05 – CampusLink : serveur web Go.
//
// Les templates HTML (html/template) génèrent les pages.
//
// Lancer : go run .
// Puis ouvrir http://localhost:8080
package main

import (
	"log"
	"net/http"
)

func main() {
	app := &App{pages: chargerTemplates()}

	mux := http.NewServeMux()

	// Fichiers statiques (CSS).
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("GET /{$}", app.accueil) // {$} : uniquement "/" exact

	// Tout le reste : 404.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	adresse := ":8080"
	log.Println("Serveur lancé sur http://localhost" + adresse)
	log.Fatal(http.ListenAndServe(adresse, journaliser(mux)))
}

// journaliser affiche chaque requête reçue dans le terminal : méthode + chemin.
func journaliser(suivant http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.Method, r.URL.RequestURI())
		suivant.ServeHTTP(w, r)
	})
}
