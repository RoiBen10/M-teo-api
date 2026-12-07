package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strings"
)

// App regroupe ce dont les handlers ont besoin.
type App struct {
	baseAPI string
	pages   map[string]*template.Template
}

// chargerTemplates lit chaque page avec le gabarit commun base.html.
// template.Must arrête le programme au démarrage si un template est faux.
func chargerTemplates() map[string]*template.Template {
	pages := map[string]*template.Template{}
	for _, nom := range []string{"accueil", "meteo"} {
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

// ---------- GET /meteo?lieu=nanterre ----------

type PageMeteo struct {
	Titre   string
	Lieux   []Lieu
	Lieu    Lieu
	Meteo   Meteo
	Barres  []Barre
	EstJour bool
	Releve  string // "2026-12-07 à 11:15"
}

func (a *App) meteo(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("lieu")
	if code == "" {
		code = "nanterre"
	}

	lieu, ok := trouverLieu(code)
	if !ok {
		// Le client a envoyé un lieu inconnu : c'est sa requête qui est en faute.
		http.Error(w, "400 – lieu inconnu", http.StatusBadRequest)
		return
	}

	m, err := recupererMeteo(construireAdresse(a.baseAPI, lieu))
	if err != nil {
		// L'API externe a échoué : notre serveur sert de passerelle -> 502.
		log.Println("météo :", err)
		http.Error(w, "502 – météo indisponible", http.StatusBadGateway)
		return
	}

	a.afficher(w, http.StatusOK, "meteo", PageMeteo{
		Titre:   "Météo – " + lieu.Nom,
		Lieux:   lieux,
		Lieu:    lieu,
		Meteo:   m,
		Barres:  preparerBarres(m.Horaire),
		EstJour: m.Actuel.EstJour == 1,
		Releve:  strings.Replace(m.Actuel.Heure, "T", " à ", 1),
	})
}
