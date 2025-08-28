package handlers

import (
	"groupie-tracker/api"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Template principal
var tpl = template.Must(template.ParseFiles("templates/index.html"))

// FILTER contient les valeurs du formulaire
type Filter struct {
	Members         int
	CreationStart   int
	CreationEnd     int
	FirstAlbumStart int
	FirstAlbumEnd   int
	Country         string
	SubCountry      string
	Search          string
	Type            string // "artist", "member", "album", "date", "location"
}

// SearchResult : une correspondance trouvée
type SearchResult struct {
	Status string // affichage "Member", "Artist/band"...
	Value  string // valeur trouvée
	Type   string // clé technique : "artist", "member", "album", "date", "location"
}

// Card : un artiste + toutes ses correspondances trouvées
type Card struct {
	Artist      api.Artist
	ValueSearch []SearchResult
}

// Suggestion : utilisé pour l’autocomplétion
type Suggestion struct {
	Texte string // texte à afficher dans la liste
	Label string // texte à afficher dans la liste
}

// PageData : envoyé au template
type PageData struct {
	Artists     []api.Artist // liste d’artistes filtrés (mode filtres)
	Cards       []Card       // liste de cartes (mode recherche textuelle)
	Filter      Filter       // filtres appliqués
	Suggestions []Suggestion
}

// ---------------------------------------------------------------------------
// PARSEFILTERS extrait et convertit les query params
// ---------------------------------------------------------------------------
func parseFilters(r *http.Request) Filter {
	q := r.URL.Query()
	toInt := func(key string, def int) int {
		if s := q.Get(key); s != "" {
			if v, err := strconv.Atoi(s); err == nil {
				return v
			}
		}
		return def
	}

	return Filter{
		Members:         toInt("members", 0),
		CreationStart:   toInt("creationStart", 1925),
		CreationEnd:     toInt("creationEnd", 2025),
		FirstAlbumStart: toInt("firstAlbumStart", 1925),
		FirstAlbumEnd:   toInt("firstAlbumEnd", 2025),
		Country:         q.Get("country"),
		SubCountry:      q.Get("subCountry"),
		Search:          q.Get("q"),
		Type:            q.Get("type"),
	}
}

// ---------------------------------------------------------------------------
// SEARCHBAR : recherche textuelle (nom, membres, album, création, location)
// ---------------------------------------------------------------------------
func Searchbar(artists []api.Artist, f Filter) []Card {
	var cards []Card

	if f.Search == "" {
		return cards
	}
	search := strings.ToLower(f.Search)

	// Sinon → recherche détaillée
	for _, a := range artists {
		var matches []SearchResult

		// Nom
		if strings.Contains(strings.ToLower(a.Name), search) {
			matches = append(matches, SearchResult{"Artist/band", a.Name, "artist"})
		}

		// Membres
		for _, m := range a.Members {
			if strings.Contains(strings.ToLower(m), search) {
				matches = append(matches, SearchResult{"Member", m, "member"})
			}
		}

		// Premier album
		if strings.Contains(strings.ToLower(a.FirstAlbum), search) {
			matches = append(matches, SearchResult{"First album", a.FirstAlbum, "album"})
		}

		// Date de création
		if strings.Contains(strconv.Itoa(a.CreationDate), f.Search) {
			matches = append(matches, SearchResult{"Creation date", strconv.Itoa(a.CreationDate), "date"})
		}

		// Locations
		locations, _ := api.FetchLocations(a.LocationsURL)
		for _, loc := range locations.Locations {
			if strings.Contains(strings.ToLower(loc), search) {
				matches = append(matches, SearchResult{"Location", loc, "location"})
			}
		}

		if len(matches) > 0 {
			cards = append(cards, Card{
				Artist:      a,
				ValueSearch: matches,
			})
		}
	}

	return cards
}

func Suggestions(artists []api.Artist) []Suggestion {
	var suggestions []Suggestion

	for _, artist := range artists {

		Location, _ := api.FetchLocations(artist.LocationsURL)

		// Suggestions pour : Groupe de Musique, Date de création du Groupe, Date de sortie du Premier Album.
		suggestions = append(suggestions,
			Suggestion{
				Texte: artist.Name,
				Label: "Band/Artist name", /*+ artist.Name*/
			},
			Suggestion{
				Texte: strconv.Itoa(artist.CreationDate),
				Label: "Creation date", /*+ artist.Name*/
			},
			Suggestion{
				Texte: artist.FirstAlbum,
				Label: "First album date", /*+ artist.Name*/
			},
		)

		// Suggestions pour les membres du groupe.
		if len(artist.Members) > 1 {
			for _, member := range artist.Members {
				suggestions = append(suggestions, Suggestion{
					Texte: member,
					Label: "Member", /*+ artist.Name*/
				})
			}
		} else {
			continue
		}
		// Suggestions pour les villes des concerts.
		for _, city := range Location.Locations {
			suggestions = append(suggestions, Suggestion{
				Texte: city,
				Label: "Concert location", /*+ artist.Name*/
			})
		}
	}
	return suggestions
}

// ---------------------------------------------------------------------------
// FILTERARTISTS applique les critères de filtrage
// ---------------------------------------------------------------------------
func filterArtists(artists []api.Artist, f Filter) []api.Artist {
	var filteredArtists []api.Artist

	for _, a := range artists {
		// Nbre de membres
		if f.Members != 0 && len(a.Members) != f.Members {
			continue
		}

		// Année de création
		if a.CreationDate < f.CreationStart || a.CreationDate > f.CreationEnd {
			continue
		}

		// Année du 1er album (format DD-MM-YYYY)
		parts := strings.Split(a.FirstAlbum, "-")
		if len(parts) == 3 {
			if year, err := strconv.Atoi(parts[2]); err == nil {
				if year < f.FirstAlbumStart || year > f.FirstAlbumEnd {
					continue
				}
			}
		}

		filteredArtists = append(filteredArtists, a)
	}
	return filteredArtists
}

// ---------------------------------------------------------------------------
// INDEX : handler principal
// ---------------------------------------------------------------------------
func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	if r.URL.Path != "/" {
		RenderError(w, http.StatusNotFound, "Page Not Found, The page you are looking for does not exist.")
		return
	}

	// 1. parse filtres
	f := parseFilters(r)

	// 2. suggestions pour le datalist
	suggestions := Suggestions(artists)

	// 3. si recherche textuelle → Searchbar
	var cards []Card
	var filteredArtists []api.Artist
	if f.Search != "" {
		cards = Searchbar(artists, f)
	} else {
		filteredArtists = filterArtists(artists, f)
	}

	// 4. préparer les données pour le template
	data := struct {
		Artists     []api.Artist
		Cards       []Card
		Filter      Filter
		Suggestions []Suggestion
	}{
		Artists:     filteredArtists,
		Cards:       cards,
		Filter:      f,
		Suggestions: suggestions,
	}

	// 5. exécution du template
	if err := tpl.Execute(w, data); err != nil {
		log.Println(err.Error())
		RenderError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
}
