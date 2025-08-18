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
	Members         []int
	CreationStart   int
	CreationEnd     int
	FirstAlbumStart int
	FirstAlbumEnd   int
	Country         string
	SubCountry      string
	Search          string
}

// PAGEDATA : artistes filtrés + valeurs du filtre pour le template
type PageData struct {
	Artists   []api.Artist
	Filter    Filter
	Locations []string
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
	}
}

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
		// filtre incomplet sur 'country/subCountry'...
		/*if f.Country != "" && a.location.Country != f.Country {
					// ici, appeler api.FetchLocations(a.LocationsURL)...
					// pour simplifier on l’omet ou on met en cache
					log.Printf("skip %q: URL lieux %q ≠ pays %q\n",
		                a.Name, a.LocationsURL, f.Country)
					continue
				}*/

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

// INDEX (handler) sert la page d’accueil (route "/") en récupérant la liste d’artistes

// V1 avant filtres... -------------------------------------------------------
/*func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	if err := tpl.Execute(w, artists); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}*/

// ---------------------------------------------------------------------------

// V2 avec filtres... --------------------------------------------------------
func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist, allLocations []string, artistLocs map[int][]string) {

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
	filteredArtists := filterArtists(artists, f, artistLocs)
	//fmt.Println("Nombre d'artistes filtrés :", len(filteredArtists))
	/*DEBUG*/
	/*if len(filteredArtists) > 0 {
		log.Printf("Premier artiste : %+v", filteredArtists[1])
	}*/

	// 4. on exécute le template avec la data
	data := PageData{Artists: filteredArtists, Filter: f, Locations: allLocations}

	if err := tpl.Execute(w, data); err != nil {
		log.Println(err.Error())
		//http.Error(w, err.Error(), http.StatusInternalServerError)
		RenderError(w, http.StatusInternalServerError, "-Test- internal server error")
		return
	}
}

// ---------------------------------------------------------------------------
