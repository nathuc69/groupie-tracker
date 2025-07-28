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
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.NotFound(w, r)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "invalid ID", http.StatusBadRequest)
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
		http.NotFound(w, r)
		return
	}

	locs, err := api.FetchLocations(found.LocationsURL)
	if err != nil {
		http.Error(w, "Unable to load locations", http.StatusBadGateway)
		return
	}
	dates, err := api.FetchDates(found.ConcertsURL)
	if err != nil {
		http.Error(w, "Unable to load dates", http.StatusBadGateway)
		return
	}
	rels, err := api.FetchRelations(found.RelationsURL)
	if err != nil {
		http.Error(w, "Unable to load relations", http.StatusBadGateway)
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
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
