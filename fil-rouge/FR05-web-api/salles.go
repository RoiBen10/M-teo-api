package main

import "strings"

// Salle : une salle de CampusLink (données en mémoire, pas encore de base SQL).
type Salle struct {
	Code       string
	Batiment   string
	Etage      int
	Places     int
	Projecteur bool
}

var salles = []Salle{
	{"A101", "A", 1, 30, true},
	{"A102", "A", 1, 24, false},
	{"A201", "A", 2, 40, true},
	{"B001", "B", 0, 120, true},
	{"B110", "B", 1, 16, false},
	{"B210", "B", 2, 28, true},
	{"C301", "C", 3, 20, false},
	{"C302", "C", 3, 35, true},
}

// trouverSalle cherche une salle par son code (sans tenir compte de la casse).
func trouverSalle(code string) (Salle, bool) {
	for _, s := range salles {
		if strings.EqualFold(s.Code, code) {
			return s, true
		}
	}
	return Salle{}, false
}

// FiltreSalles : les critères choisis par l'utilisateur dans le formulaire.
type FiltreSalles struct {
	Recherche  string
	Batiment   string
	PlacesMin  int
	Projecteur bool
	Tri        string // "code", "places"
}

// filtrerSalles renvoie les salles qui respectent tous les critères, triées.
func filtrerSalles(f FiltreSalles) []Salle {
	resultat := []Salle{}
	for _, s := range salles {
		if f.Recherche != "" && !strings.Contains(strings.ToLower(s.Code), strings.ToLower(f.Recherche)) {
			continue
		}
		if f.Batiment != "" && s.Batiment != f.Batiment {
			continue
		}
		if s.Places < f.PlacesMin {
			continue
		}
		if f.Projecteur && !s.Projecteur {
			continue
		}
		resultat = append(resultat, s)
	}

	// Tri à bulles simple : par nombre de places décroissant si demandé.
	if f.Tri == "places" {
		for i := 0; i < len(resultat); i++ {
			for j := 0; j < len(resultat)-1-i; j++ {
				if resultat[j].Places < resultat[j+1].Places {
					resultat[j], resultat[j+1] = resultat[j+1], resultat[j]
				}
			}
		}
	}
	return resultat
}
