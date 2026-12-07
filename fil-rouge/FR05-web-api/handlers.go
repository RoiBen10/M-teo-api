package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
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
	for _, nom := range []string{"accueil", "meteo", "salles", "salle", "erreur"} {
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

// PageErreur : données de la page d'erreur.
type PageErreur struct {
	Titre   string
	Code    int
	Message string
}

func (a *App) erreur(w http.ResponseWriter, code int, message string) {
	a.afficher(w, code, "erreur", PageErreur{
		Titre:   strconv.Itoa(code) + " " + http.StatusText(code),
		Code:    code,
		Message: message,
	})
}

// ---------- GET / ----------

func (a *App) accueil(w http.ResponseWriter, r *http.Request) {
	a.afficher(w, http.StatusOK, "accueil", map[string]any{
		"Titre":    "Accueil",
		"NbSalles": len(salles),
		"NbLieux":  len(lieux),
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
		a.erreur(w, http.StatusBadRequest, "Le lieu « "+code+" » n'existe pas.")
		return
	}

	m, err := recupererMeteo(construireAdresse(a.baseAPI, lieu))
	if err != nil {
		// L'API externe a échoué : notre serveur sert de passerelle -> 502.
		log.Println("météo :", err)
		a.erreur(w, http.StatusBadGateway, "La météo est indisponible pour le moment. Réessayez dans quelques minutes.")
		// Le détail technique reste dans le terminal (log), pas sur la page.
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

// ---------- GET /salles?q=&batiment=&places=&projecteur=on&tri= ----------

type PageSalles struct {
	Titre     string
	Filtre    FiltreSalles
	Salles    []Salle
	Total     int
	Batiments []string
}

func (a *App) listeSalles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	placesMin, err := strconv.Atoi(q.Get("places"))
	if err != nil || placesMin < 0 {
		placesMin = 0 // valeur absente ou invalide : pas de filtre
	}

	f := FiltreSalles{
		Recherche:  q.Get("q"),
		Batiment:   q.Get("batiment"),
		PlacesMin:  placesMin,
		Projecteur: q.Get("projecteur") == "on",
		Tri:        q.Get("tri"),
	}

	resultat := filtrerSalles(f)
	a.afficher(w, http.StatusOK, "salles", PageSalles{
		Titre:     "Salles",
		Filtre:    f,
		Salles:    resultat,
		Total:     len(salles),
		Batiments: []string{"A", "B", "C"},
	})
}

// ---------- GET /salles/{code} ----------

func (a *App) detailSalle(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	s, ok := trouverSalle(code)
	if !ok {
		a.erreur(w, http.StatusNotFound, "La salle « "+code+" » n'existe pas.")
		return
	}
	a.afficher(w, http.StatusOK, "salle", map[string]any{
		"Titre": "Salle " + s.Code,
		"Salle": s,
	})
}

// ---------- Toute autre adresse ----------

func (a *App) introuvable(w http.ResponseWriter, r *http.Request) {
	a.erreur(w, http.StatusNotFound, "La page « "+r.URL.Path+" » n'existe pas.")
}
