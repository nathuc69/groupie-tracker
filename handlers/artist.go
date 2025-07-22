package handlers

import (
	"groupie-tracker/api"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

var artistTpl = template.Must(template.ParseFiles("templates/artist.html"))

// Artist affiche la page d’un artiste donné
func Artist(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	//  1. Récupérer l’ID dans l’URL
	//     /artist/3 → ["", "artist", "3"]
	//     /gestion error → 404
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 || parts[2] == "" {
		RenderError(w, 404, "Page Not Found, The page you are looking for does not exist.")
		log.Print(r.Method, " ", http.StatusNotFound, " ", r.URL.Path)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		RenderError(w, 500, "Invalid ID")
		log.Print(r.Method, " ", http.StatusInternalServerError, " ", r.URL.Path)
		return
	}

	// 2) Chercher l’artiste
	var found *api.Artist
	for i := range artists {
		if artists[i].ID == id {
			found = &artists[i]
			break
		}
	}
	if found == nil {
		RenderError(w, 404, "Page Not Found, The page you are looking for does not exist.")
		log.Print(r.Method, " ", http.StatusNotFound, " ", r.URL.Path)
		return
	}

	// 3) Rendre le template avec l’artiste
	/*if err := artistTpl.Execute(w, found); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}*/

	//avec les données des autres tables:
	// Charger dynamiquement les sous-ressources
	locs, err := api.FetchLocations(found.LocationsURL)
	if err != nil {
		RenderError(w, 502, "Unable to load locations...")
		log.Print(r.Method, " ", http.StatusBadGateway, " ", r.URL.Path)
		return
	}
	dates, err := api.FetchDates(found.ConcertsURL)
	if err != nil {
		RenderError(w, 502, "Unable to load locations...")
		log.Print(r.Method, " ", http.StatusBadGateway, " ", r.URL.Path)
		return
	}
	rels, err := api.FetchRelations(found.RelationsURL)
	if err != nil {
		RenderError(w, 502, "Unable to load locations...")
		log.Print(r.Method, " ", http.StatusBadGateway, " ", r.URL.Path)
		return
	}

	// ViewModel pour le template
	data := struct {
		api.Artist
		Locations []string
		Dates     []string
		Relations map[string][]string
	}{
		Artist:    *found,
		Locations: locs.Locations,
		Dates:     dates.Dates,
		Relations: rels.Relations,
	}

	if err := artistTpl.Execute(w, data); err != nil {
		RenderError(w, 500, "internal server error")
		log.Print(r.Method, " ", http.StatusInternalServerError, " ", r.URL.Path)
	}

	log.Print(r.Method, " ", 200, " ", r.URL.Path)
}
