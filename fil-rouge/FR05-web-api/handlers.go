package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

// App regroupe ce dont les handlers ont besoin.
type App struct {
	pages map[string]*template.Template
}

// chargerTemplates lit chaque page avec le gabarit commun base.html.
// template.Must arrête le programme au démarrage si un template est faux.
func chargerTemplates() map[string]*template.Template {
	pages := map[string]*template.Template{}
	for _, nom := range []string{"accueil"} {
		pages[nom] = template.Must(template.ParseFiles(
			"templates/base.html",
			"templates/"+nom+".html",
		))
	}
	return pages
}

// afficher exécute un template et envoie la page avec le bon code de statut.
// On écrit d'abord dans un tampon : si le template échoue, on renvoie un 500 propre.
func (a *App) afficher(w http.ResponseWriter, statut int, nom string, donnees any) {
	var tampon bytes.Buffer
	if err := a.pages[nom].ExecuteTemplate(&tampon, "base", donnees); err != nil {
		log.Println("erreur de template :", err)
		http.Error(w, "500 – erreur interne du serveur", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statut)
	tampon.WriteTo(w)
}

// ---------- GET / ----------

func (a *App) accueil(w http.ResponseWriter, r *http.Request) {
	a.afficher(w, http.StatusOK, "accueil", map[string]any{
		"Titre": "Accueil",
	})
}
