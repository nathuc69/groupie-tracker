package handlers

import (
	"groupie-tracker/api"
	"groupie-tracker/geo"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Clé API Geoapify
const geoapifyAPIKey = "516cd2fbacbc465cb04c31ac4a3a8674"

// 🖼️ Template HTML pour la page artiste
var artistTpl = template.Must(template.ParseFiles("templates/artist.html"))

func Artist(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	//  1. Récupérer l’ID dans l’URL
	//     /artist/3 → ["", "artist", "3"]
	//     /gestion error → 404
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 || parts[2] == "" {
		RenderError(w, 404, "Page Not Found, The page you are looking for does not exist.")
		//log.Print(r.Method, " ", http.StatusNotFound, " ", r.URL.Path)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, 500, "Invalid ID")
		//log.Print(r.Method, " ", http.StatusInternalServerError, " ", r.URL.Path)
		return
	}

	var found *api.Artist
	for i := range artists {
		if artists[i].ID == id {
			found = &artists[i]
			break
		}
	}
	if found == nil {
		RenderError(w, 404, "Page Not Found, The page you are looking for does not exist.")
		//log.Print(r.Method, " ", http.StatusNotFound, " ", r.URL.Path)
		return
	}

	//avec les données des autres tables:
	// Charger dynamiquement les sous-ressources
	locs, err := api.FetchLocations(found.LocationsURL)
	if err != nil {
		RenderError(w, 502, "Unable to load locations")
		//log.Print(r.Method, " ", http.StatusBadGateway, " ", r.URL.Path)
		/*http.Error(w, "Unable to load locations", http.StatusBadGateway)*/
		return
	}
	dates, err := api.FetchDates(found.ConcertsURL)
	if err != nil {
		RenderError(w, 502, "Unable to load locations")
		//log.Print(r.Method, " ", http.StatusBadGateway, " ", r.URL.Path)
		/*http.Error(w, "Unable to load dates", http.StatusBadGateway)*/
		return
	}
	rels, err := api.FetchRelations(found.RelationsURL)
	if err != nil {
		RenderError(w, 502, "Unable to load locations")
		//log.Print(r.Method, " ", http.StatusBadGateway, " ", r.URL.Path)
		/*http.Error(w, "Unable to load relations", http.StatusBadGateway)
		 */
		return
	}

	// Géo → coordonnées
	var coords []geo.Coord
	for _, loc := range locs.Locations {
		clean := geo.CleanLocationName(loc)
		coord, err := geo.GeocodeLocation(clean, geoapifyAPIKey)
		if err != nil {
			log.Printf("Erreur geocoding pour %s : %v", clean, err)
			continue
		}
		coords = append(coords, coord)
	}

	staticMap := geo.BuildStaticMapURL(coords)
	// log.Println("Static map URL:", staticMap)

	data := struct {
		api.Artist
		Locations    []string
		Dates        []string
		Relations    map[string][]string
		Coords       []geo.Coord
		StaticMapURL string
	}{
		Artist:       *found,
		Locations:    locs.Locations,
		Dates:        dates.Dates,
		Relations:    rels.DatesLocations,
		Coords:       coords,
		StaticMapURL: staticMap,
	}

	if err := artistTpl.Execute(w, data); err != nil {
		RenderError(w, 500, "internal server error")
		//log.Print(r.Method, " ", http.StatusInternalServerError, " ", r.URL.Path)
	}

	//log.Print(r.Method, " ", 200, " ", r.URL.Path)
}
