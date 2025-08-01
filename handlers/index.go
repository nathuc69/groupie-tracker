package handlers

import (
	"groupie-tracker/api"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// traitement du template Index, dans tpl:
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
}

type SearchResult struct {
	Status string
	Value  string
}

// PAGEDATA : artistes filtrés + valeurs du filtre pour le template
type PageData struct {
	Artists     []api.Artist
	Filter      Filter
	ValueSearch []SearchResult
}

// PARSEFILTERS extrait et convertit les query params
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
	}
}

func Searchbar(artists []api.Artist, f Filter) ([]api.Artist, []SearchResult) {
	var filteredArtists []api.Artist
	var ValueSearch []SearchResult

	if f.Search == "" {
		return artists, ValueSearch
	}

	for _, a := range artists {

		location, err := api.FetchLocations(a.LocationsURL)

		if err != nil {
			log.Printf("Error fetching locations for artist %s: %v", a.Name, err)
			continue
		}
		// WARNING version JRAMOSCL incomplète de recherche textuelle 'Search':
		if f.Search != "" && strings.Contains(strings.ToLower(a.Name), strings.ToLower(f.Search)) {
			ValueSearch = append(ValueSearch, SearchResult{Status: "Artist/band", Value: a.Name})
			filteredArtists = append(filteredArtists, a)

			log.Printf(a.Name)
			//continue
		}
		for _, m := range a.Members {
			if f.Search != "" && strings.Contains(strings.ToLower(m), strings.ToLower(f.Search)) && len(a.Members) != 1 {
				ValueSearch = append(ValueSearch, SearchResult{Status: "Member", Value: m})
				filteredArtists = append(filteredArtists, a)

				log.Printf("Member: test")
				log.Printf(m)
				//continue
			}
		}
		if f.Search != "" && strings.Contains(strings.ToLower(a.FirstAlbum), strings.ToLower(f.Search)) {
			ValueSearch = append(ValueSearch, SearchResult{Status: "First album", Value: a.FirstAlbum})
			filteredArtists = append(filteredArtists, a)

			log.Printf(a.FirstAlbum)
			//continue
		}
		if f.Search != "" && strings.Contains(strings.ToLower(strconv.Itoa(a.CreationDate)), strings.ToLower(f.Search)) {
			ValueSearch = append(ValueSearch, SearchResult{Status: "Creation date", Value: strconv.Itoa(a.CreationDate)})
			log.Printf(strconv.Itoa(a.CreationDate))
			filteredArtists = append(filteredArtists, a)

			//continue
		}
		for _, loc := range location.Locations {
			if f.Search != "" && strings.Contains(strings.ToLower(loc), strings.ToLower(f.Search)) {
				ValueSearch = append(ValueSearch, SearchResult{Status: "Country", Value: loc})
				filteredArtists = append(filteredArtists, a)

				log.Printf(loc)
				//continue
			}
		}
	}

	return filteredArtists, ValueSearch
}

// FILTERARTISTS applique chaque critère
func filterArtists(artists []api.Artist, f Filter) []api.Artist {
	var filteredArtists []api.Artist

	for _, a := range artists {

		// Nbre de membres:
		if f.Members != 0 && len(a.Members) != f.Members {
			//log.Printf("skip %q: %d membres ≠ %d\n", a.Name, len(a.Members), f.Members)
			continue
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
		// filtre incomplet sur 'country/subCountry'...
		/*if f.Country != "" && a.location.Country != f.Country {
					// ici, appeler api.FetchLocations(a.LocationsURL)...
					// pour simplifier on l’omet ou on met en cache
					log.Printf("skip %q: URL lieux %q ≠ pays %q\n",
		                a.Name, a.LocationsURL, f.Country)
					continue
				}*/

		filteredArtists = append(filteredArtists, a)
	}
	return filteredArtists
}

// INDEX (handler) sert la page d’accueil (route "/") en récupérant la liste d’artistes

// V1 avant filtres... -------------------------------------------------------
/*func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	if err := tpl.Execute(w, artists); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}*/

// ---------------------------------------------------------------------------

// V2 avec filtres... --------------------------------------------------------
func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist) {

	if r.URL.Path != "/" {
		RenderError(w, http.StatusNotFound, "Page Not Found, The page you are looking for does not exist.")
		return
	}

	// 1. on parse les filtres
	f := parseFilters(r)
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
	SearchA, resultbar := Searchbar(artists, f)
	filteredArtists := filterArtists(artists, f)
	filteredArtists = SearchA

	//fmt.Println("Nombre d'artistes filtrés :", len(filteredArtists))
	/*DEBUG*/
	/*if len(filteredArtists) > 0 {
		log.Printf("Premier artiste : %+v", filteredArtists[1])
	}*/
	// 4. on exécute le template avec la data
	data := PageData{Artists: filteredArtists, Filter: f, ValueSearch: resultbar}

	if err := tpl.Execute(w, data); err != nil {
		log.Println(err.Error())
		//http.Error(w, err.Error(), http.StatusInternalServerError)
		RenderError(w, http.StatusInternalServerError, "-Test- internal server error")
		return
	}
}

// ---------------------------------------------------------------------------
