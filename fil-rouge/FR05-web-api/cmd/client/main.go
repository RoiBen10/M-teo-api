// FR05 - Séance 1 : premier client Go pour l'API météo du campus.
//
// Le programme :
//  1. envoie une requête GET à l'API météo (Open-Meteo) ;
//  2. teste l'erreur réseau, ferme le corps, vérifie le code de statut ;
//  3. décode le JSON dans des structs ;
//  4. affiche la météo actuelle du campus de Nanterre.
//
// Lancer : go run ./cmd/client
// Pour viser l'API locale vue en cours : go run ./cmd/client http://localhost:8081
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// Adresse de l'API par défaut (Open-Meteo, gratuite, sans clé).
const apiParDefaut = "https://api.open-meteo.com"

// Coordonnées du campus Ynov Nanterre.
const (
	latitude  = 48.89
	longitude = 2.20
)

// Unites décrit l'objet JSON "current_units".
// {"temperature_2m": "°C", "wind_speed_10m": "km/h"}
type Unites struct {
	Temperature string `json:"temperature_2m"`
	Vent        string `json:"wind_speed_10m"`
	Humidite    string `json:"relative_humidity_2m"`
}

// Actuel décrit l'objet JSON "current".
// {"time": "2026-11-16T10:00", "temperature_2m": 8.4, "wind_speed_10m": 12.1, ...}
type Actuel struct {
	Heure       string  `json:"time"`           // une date JSON est une chaîne
	Temperature float64 `json:"temperature_2m"` // nombre JSON -> float64
	Vent        float64 `json:"wind_speed_10m"`
	Humidite    float64 `json:"relative_humidity_2m"`
	EstJour     int     `json:"is_day"` // 1 = jour, 0 = nuit (entier sûr)
}

// Meteo décrit toute la réponse JSON de /v1/forecast.
// Les champs commencent par une majuscule : sinon encoding/json ne les remplit pas.
type Meteo struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Fuseau    string  `json:"timezone"`
	Unites    Unites  `json:"current_units"` // objet JSON -> struct
	Actuel    Actuel  `json:"current"`       // objet JSON -> struct
}

// construireAdresse fabrique l'URL complète : schéma + hôte + chemin + paramètres.
// (url.Values sera vu à la séance 2 ; ici les valeurs n'ont ni espace ni accent.)
func construireAdresse(baseAPI string, lat, lon float64) string {
	return fmt.Sprintf(
		"%s/v1/forecast?latitude=%.2f&longitude=%.2f&current=temperature_2m,wind_speed_10m,relative_humidity_2m,is_day&timezone=Europe/Paris",
		baseAPI, lat, lon,
	)
}

// recupererMeteo appelle l'API et renvoie la météo décodée.
// Ordre à retenir : 1. tester err ; 2. defer Close ; 3. tester le statut ; 4. décoder.
func recupererMeteo(adresse string) (Meteo, error) {
	var m Meteo

	// Étape 1 : appeler l'API.
	resp, err := http.Get(adresse)
	if err != nil {
		// Réseau coupé, API arrêtée, adresse injoignable...
		return m, fmt.Errorf("appel impossible : %w", err)
	}
	// Libère la connexion à la fin de la fonction (seulement si err == nil).
	defer resp.Body.Close()

	// Étape 2 : vérifier le code de statut AVANT de lire le corps.
	// http.Get ne renvoie PAS d'erreur sur un 404 ou un 500 : c'est à nous de tester.
	if resp.StatusCode != http.StatusOK {
		return m, fmt.Errorf("l'API a répondu %d (%s) : %s",
			resp.StatusCode, http.StatusText(resp.StatusCode), quiEstEnFaute(resp.StatusCode))
	}

	// Étape 3 + 4 : décoder le corps JSON dans la struct (le & permet de la remplir).
	err = json.NewDecoder(resp.Body).Decode(&m)
	if err != nil {
		return m, fmt.Errorf("JSON illisible : %w", err)
	}

	return m, nil
}

// quiEstEnFaute lit le premier chiffre du code de statut.
func quiEstEnFaute(code int) string {
	switch code / 100 {
	case 2:
		return "succès, personne n'est en faute"
	case 3:
		return "redirection, il faut aller ailleurs"
	case 4:
		return "erreur du client : notre requête est en faute"
	case 5:
		return "erreur du serveur : l'API est en faute"
	default:
		return "code inconnu"
	}
}

func afficherMeteo(m Meteo) {
	moment := "nuit"
	if m.Actuel.EstJour == 1 {
		moment = "jour"
	}

	fmt.Println("=== Météo du campus Ynov Nanterre ===")
	fmt.Printf("Position    : %.4f, %.4f (%s)\n", m.Latitude, m.Longitude, m.Fuseau)
	fmt.Printf("Relevé      : %s (%s)\n", m.Actuel.Heure, moment)
	fmt.Printf("Température : %.1f %s\n", m.Actuel.Temperature, m.Unites.Temperature)
	fmt.Printf("Vent        : %.1f %s\n", m.Actuel.Vent, m.Unites.Vent)
	fmt.Printf("Humidité    : %.0f %s\n", m.Actuel.Humidite, m.Unites.Humidite)
}

func main() {
	baseAPI := apiParDefaut
	if len(os.Args) > 1 {
		baseAPI = os.Args[1] // ex. http://localhost:8081
	}

	adresse := construireAdresse(baseAPI, latitude, longitude)
	fmt.Println("GET", adresse)
	fmt.Println()

	meteo, err := recupererMeteo(adresse)
	if err != nil {
		// On n'utilise pas panic : on affiche un message clair et on sort proprement.
		fmt.Println("Erreur :", err)
		os.Exit(1)
	}

	afficherMeteo(meteo)
}
