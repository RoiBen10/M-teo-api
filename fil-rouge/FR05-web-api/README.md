# FR05 – CampusLink : application web Go + API météo

Deux parties :

1. **Le serveur web** (dossier racine) : pages HTML générées avec `html/template`,
   météo avec filtre par lieu et graphique, liste de salles avec filtres et tri.
2. **Le client terminal de la séance 1** (`cmd/client/`) : le premier client HTTP.

---

## Partie 2 – Serveur web

### Lancer

```bash
go run .
```

Puis ouvrir http://localhost:8080. Pour viser l'API locale du cours :

```bash
API_METEO=http://localhost:8081 go run .
```

### Organisation

```
FR05-web-api/
├── main.go          serveur : routes + journal des requêtes
├── handlers.go      un handler par route, rendu des templates, pages d'erreur
├── meteo.go         client de l'API météo (url.Values, timeout) + données du graphique
├── salles.go        données des salles + filtres + tri
├── templates/
│   ├── base.html    gabarit commun (en-tête, menu, pied de page)
│   ├── accueil.html
│   ├── meteo.html
│   ├── salles.html
│   ├── salle.html
│   └── erreur.html  page commune pour 400, 404, 502, 500
├── static/style.css
└── cmd/client/      client terminal de la séance 1
```

Backend : `meteo.go` et `salles.go` récupèrent et préparent les données.
Frontend : les templates les affichent. Les handlers font le lien entre les deux.

### Routes

| Route | Rôle | Codes possibles |
|---|---|---|
| `GET /` | accueil | 200 |
| `GET /meteo?lieu=nanterre` | météo actuelle + graphique des 24 h | 200, 400 (lieu inconnu), 502 (API en panne) |
| `GET /salles?q=&batiment=&places=&projecteur=on&tri=places` | liste filtrée et triée | 200 |
| `GET /salles/{code}` | détail d'une salle | 200, 404 |
| toute autre adresse | page introuvable | 404 |
| `GET /static/...` | fichiers CSS | 200 |

### Gestion des erreurs

| Situation | Ce qui se passe |
|---|---|
| Lieu inconnu (`/meteo?lieu=atlantis`) | page **400** : la requête du client est en faute |
| API météo arrêtée ou lente (plus de 5 s) | page **502** : l'API externe est en faute, notre serveur sert de passerelle |
| API qui répond 404/500 | page **502**, statut testé avec `resp.StatusCode` |
| JSON illisible | page **502** |
| Salle inconnue (`/salles/Z999`) | page **404** |
| Template faux | **500** ; le template s'exécute dans un tampon avant l'envoi |
| Données horaires manquantes | message « Prévisions indisponibles » au lieu de planter |
| `places=abc` dans l'URL | ignoré, aucun filtre sur les places |

Le détail technique d'une erreur s'affiche dans le terminal, pas sur la page.

### Notions utilisées

- `http.NewServeMux` avec des motifs Go 1.22 : `GET /salles/{code}`, `r.PathValue("code")`, `GET /{$}`.
- `r.URL.Query().Get(...)` pour lire les filtres du formulaire (méthode GET).
- `url.Values` + `Encode()` pour construire l'URL de l'API.
- `http.Client{Timeout: 5 * time.Second}` pour le délai maximal.
- `html/template` : `{{define}}`, `{{block}}`, `{{range}}`, `{{if}}`, `{{eq}}`, `{{printf}}`, `$` pour remonter aux données de la page.
- Tableaux JSON (`"hourly"`) décodés dans des slices `[]string` et `[]float64`.
- Graphique en barres en HTML/CSS seulement : la hauteur de chaque barre est calculée côté Go.

---

## Partie 1 – Client terminal (séance 1)

### Lancer

```bash
go run ./cmd/client                          # API réelle Open-Meteo
go run ./cmd/client http://localhost:8081    # API locale du cours (si elle tourne)
```

Exemple de sortie :

```
=== Météo du campus Ynov Nanterre ===
Position    : 48.8814, 2.2058 (Europe/Paris)
Relevé      : 2026-12-07T11:15 (jour)
Température : 0.7 °C
Vent        : 4.3 km/h
Humidité    : 90 %
```

### Observer la requête avec curl

```bash
curl -i "https://api.open-meteo.com/v1/forecast?latitude=48.89&longitude=2.20&current=temperature_2m,wind_speed_10m"
```

- Méthode : `GET`
- Chemin : `/v1/forecast`, paramètres : `latitude`, `longitude`, `current`
- Statut : `200 OK`
- `Content-Type: application/json`

### Ce que fait le code (`cmd/client/main.go`)

| Étape | Code | Pourquoi |
|---|---|---|
| 1. Appeler | `http.Get(adresse)` puis `if err != nil` | `err` = l'échange a échoué (réseau, API arrêtée) |
| 2. Fermer | `defer resp.Body.Close()` | libère la connexion ; placé **après** le test de `err` |
| 3. Statut | `if resp.StatusCode != http.StatusOK` | `http.Get` ne renvoie pas d'erreur sur 404/500 |
| 4. Décoder | `json.NewDecoder(resp.Body).Decode(&m)` | remplit la struct `Meteo` |

Correspondance JSON → Go utilisée :

| JSON | Exemple | Go |
|---|---|---|
| objet | `"current": {...}` | struct `Actuel` |
| nombre | `"temperature_2m": 0.7` | `float64` |
| nombre entier | `"is_day": 1` | `int` |
| chaîne | `"time": "2026-12-07T11:15"` | `string` |

### Cas d'erreur testés

| Situation | Message affiché |
|---|---|
| Mauvais chemin (`go run ./cmd/client https://api.open-meteo.com/mauvais-chemin`) | `l'API a répondu 404 (Not Found) : erreur du client : notre requête est en faute` |
| API arrêtée (`go run ./cmd/client http://localhost:8081` sans serveur) | `appel impossible : ... connection refused` |

Le programme ne plante jamais : il affiche l'erreur et sort avec le code 1.

### Réponses – « Pour vérifier vos acquis »

1. `latitude=48.89` est un **paramètre de requête** (paire `nom=valeur` après le `?`).
2. L'en-tête **`Content-Type`** (`application/json`).
3. Un 503 commence par 5 : **le serveur** est en faute (service indisponible ou surchargé).
4. `err` vaut **`nil`** : un 404 est une réponse HTTP valide pour Go. Il faut tester `resp.StatusCode`.
5. Une **slice** : `[]int` (ou `[]float64`).
6. Le champ `t` commence par une **minuscule** : il n'est pas exporté, `encoding/json` ne le remplit pas. Il faut écrire `T float64 \`json:"temperature_2m"\``.
7. Pour **libérer la connexion** à la fin de la fonction, quoi qu'il arrive.
8. Tester `err` → `defer resp.Body.Close()` → tester le statut → décoder.
