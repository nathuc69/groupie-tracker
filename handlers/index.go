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
	Members         []int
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
	Locations   []string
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

	// pour les champs avec plusieurs checkbox
	toIntSlice := func(key string) []int {
		var result []int
		for _, s := range q[key] {
			if v, err := strconv.Atoi(s); err == nil {
				result = append(result, v)
			}
		}
		return result
	}

	return Filter{
		Members:         toIntSlice("members"),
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
// FILTERARTISTS applique chaque critère
func filterArtists(artists []api.Artist, f Filter, artistLocs map[int][]string) []api.Artist {
	var filteredArtists []api.Artist

	for _, a := range artists {
		// WARNING version JRAMOSCL incomplète de recherche textuelle 'Search':
		/*if f.Search != "" &&
			!strings.Contains(strings.ToLower(a.Name), strings.ToLower(f.Search)) {
			log.Printf("skip %q: texte ne matche pas %q\n", a.Name, f.Search)
			continue
		}*/

		// Nbre de membres:
		// Si l'utilisateur a coché au moins une case
		if len(f.Members) > 0 {
			match := false
			for _, m := range f.Members {
				if len(a.Members) == m { // comparaison sécurisée int vs int
					match = true
					break
				}
			}
			if !match {
				continue // skip l'artiste
			}
		}

		// année de création:
		if a.CreationDate < f.CreationStart ||
			a.CreationDate > f.CreationEnd {
			/*log.Printf("skip %q: création %d hors [%d–%d]\n",
			a.Name, a.CreationDate, f.CreationStart, f.CreationEnd)*/
			continue
		}
		// année du 1er album (on extrait l'année du format DD-MM-YYYY)!!:
		parts := strings.Split(a.FirstAlbum, "-")
		year, _ := strconv.Atoi(parts[2])
		if year < f.FirstAlbumStart || year > f.FirstAlbumEnd {
			/*log.Printf("skip %q: 1er album %d hors [%d–%d]\n",
			a.Name, year, f.FirstAlbumStart, f.FirstAlbumEnd)*/
			continue
		}

		// Si f.Subcountry est vide on applique pas de filtre
		// On va chercher dans la carte artistLocs la liste des lieux pour l'artiste en cours (a.ID)
		// On initialise une variable found pour savoir si on a trouvé un lieu qui correspond au filtre
		// On parcourt tous les lieux de l'artiste et on compare les deux chaînes sans tenir compte des majuscules/minuscules
		// Si un lieu correspond on arrête la boucle interne, si rien ne correspond on passe à l'artiste suivant
		if f.SubCountry != "" {
			locs := artistLocs[a.ID]
			found := false
			for _, l := range locs {
				if strings.EqualFold(strings.TrimSpace(l), strings.TrimSpace(f.SubCountry)) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		filteredArtists = append(filteredArtists, a)
	}
	return filteredArtists
}

// ---------------------------------------------------------------------------
// INDEX : handler principal
// ---------------------------------------------------------------------------

// V2 avec filtres... --------------------------------------------------------
func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist, allLocations []string, artistLocs map[int][]string) {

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
		filteredArtists = filterArtists(artists, f, artistLocs)
	}

	// 5. exécution du template
	//log.Printf("Filters: %+v", f)

	// 2. on récupère tous les artistes
	/*artists, err := api.FetchArtists("https://groupietrackers.herokuapp.com/api/artists")
	  if err != nil {
	  	http.Error(w, err.Error(), http.StatusInternalServerError)
	  	return
	  }*/
	/*DEBUG*/
	//log.Printf("Total artists: %d", len(artists))
	/*DEBUG if len(artists) > 0 {
		log.Printf("Premier artiste : %+v", artists[0])
	}*/

	// 3. on filtre
	//fmt.Println("Nombre d'artistes filtrés :", len(filteredArtists))
	/*DEBUG*/
	/*if len(filteredArtists) > 0 {
		log.Printf("Premier artiste : %+v", filteredArtists[1])
	}*/

	// 4. on exécute le template avec la data
	data := struct {
		Artists     []api.Artist
		Cards       []Card
		Filter      Filter
		Suggestions []Suggestion
		Locations   []string
	}{
		Artists:     filteredArtists,
		Cards:       cards,
		Filter:      f,
		Suggestions: suggestions,
		Locations:   allLocations,
	}

	if err := tpl.Execute(w, data); err != nil {
		log.Println(err.Error())
		RenderError(w, http.StatusInternalServerError, "Internal server error")
		return
	}
}
