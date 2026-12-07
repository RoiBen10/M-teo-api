package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"time"
)

// Lieu : un endroit dont on peut demander la météo.
type Lieu struct {
	Code      string
	Nom       string
	Latitude  float64
	Longitude float64
}

// Liste des lieux proposés dans le filtre de la page météo.
var lieux = []Lieu{
	{"nanterre", "Campus Ynov Nanterre", 48.89, 2.20},
	{"paris", "Paris", 48.86, 2.35},
	{"lyon", "Lyon", 45.76, 4.84},
	{"bordeaux", "Bordeaux", 44.84, -0.58},
	{"lille", "Lille", 50.63, 3.06},
	{"marseille", "Marseille", 43.30, 5.37},
}

// trouverLieu cherche un lieu par son code. ok vaut false s'il n'existe pas.
func trouverLieu(code string) (Lieu, bool) {
	for _, l := range lieux {
		if l.Code == code {
			return l, true
		}
	}
	return Lieu{}, false
}

// ---------- Structs qui décrivent le JSON de l'API ----------

type Unites struct {
	Temperature string `json:"temperature_2m"`
	Vent        string `json:"wind_speed_10m"`
	Humidite    string `json:"relative_humidity_2m"`
}

type Actuel struct {
	Heure       string  `json:"time"`
	Temperature float64 `json:"temperature_2m"`
	Vent        float64 `json:"wind_speed_10m"`
	Humidite    float64 `json:"relative_humidity_2m"`
	EstJour     int     `json:"is_day"`
}

// Horaire : "hourly" contient des tableaux JSON -> des slices en Go.
// {"time": ["2026-12-07T00:00", ...], "temperature_2m": [0.7, 1.2, ...]}
type Horaire struct {
	Heures       []string  `json:"time"`
	Temperatures []float64 `json:"temperature_2m"`
	Pluie        []float64 `json:"precipitation_probability"`
}

type Meteo struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Fuseau    string  `json:"timezone"`
	Unites    Unites  `json:"current_units"`
	Actuel    Actuel  `json:"current"`
	Horaire   Horaire `json:"hourly"`
}

// ---------- Client HTTP ----------

// Client avec un délai maximal : si l'API ne répond pas en 5 s, on abandonne.
var clientHTTP = &http.Client{Timeout: 5 * time.Second}

// construireAdresse utilise url.Values : les paramètres sont encodés proprement.
func construireAdresse(baseAPI string, l Lieu) string {
	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%.2f", l.Latitude))
	params.Set("longitude", fmt.Sprintf("%.2f", l.Longitude))
	params.Set("current", "temperature_2m,wind_speed_10m,relative_humidity_2m,is_day")
	params.Set("hourly", "temperature_2m,precipitation_probability")
	params.Set("forecast_hours", "24")
	params.Set("timezone", "Europe/Paris")
	return baseAPI + "/v1/forecast?" + params.Encode()
}

// recupererMeteo : tester err, defer Close, tester le statut, décoder.
func recupererMeteo(adresse string) (Meteo, error) {
	var m Meteo

	resp, err := clientHTTP.Get(adresse)
	if err != nil {
		return m, fmt.Errorf("appel impossible (API arrêtée ou délai dépassé) : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return m, fmt.Errorf("l'API météo a répondu %d (%s)", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return m, fmt.Errorf("JSON illisible : %w", err)
	}
	return m, nil
}

// ---------- Préparation des données pour le graphique ----------

// Barre : une colonne du graphique des 24 prochaines heures.
type Barre struct {
	Heure       string  // "14h"
	Temperature float64 // 8.4
	Arrondi     int     // 8 (int : évite l'affichage "-0")
	Pluie       float64 // probabilité en %
	Hauteur     int     // hauteur de la barre en % (10 à 100)
}

// preparerBarres transforme les tableaux "hourly" en barres prêtes à afficher.
// Gère les données manquantes : on s'arrête à la plus courte des slices.
func preparerBarres(h Horaire) []Barre {
	n := len(h.Heures)
	if len(h.Temperatures) < n {
		n = len(h.Temperatures)
	}
	if n == 0 {
		return nil
	}

	min, max := h.Temperatures[0], h.Temperatures[0]
	for i := 0; i < n; i++ {
		if h.Temperatures[i] < min {
			min = h.Temperatures[i]
		}
		if h.Temperatures[i] > max {
			max = h.Temperatures[i]
		}
	}
	ecart := max - min
	if ecart == 0 {
		ecart = 1
	}

	barres := make([]Barre, 0, n)
	for i := 0; i < n; i++ {
		heure := h.Heures[i]
		if len(heure) >= 13 { // "2026-12-07T14:00" -> "14h"
			heure = heure[11:13] + "h"
		}
		pluie := 0.0
		if i < len(h.Pluie) {
			pluie = h.Pluie[i]
		}
		hauteur := 10 + int((h.Temperatures[i]-min)/ecart*90)
		arrondi := int(math.Round(h.Temperatures[i]))
		barres = append(barres, Barre{heure, h.Temperatures[i], arrondi, pluie, hauteur})
	}
	return barres
}
