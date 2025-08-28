package main

import (
	"groupie-tracker/api"
	"groupie-tracker/handlers"
	"log"
	"net/http"
)

var artists []api.Artist

func main() {
	mux := http.NewServeMux()

	var err error
	artists, err = api.FetchArtists("https://groupietrackers.herokuapp.com/api/artists")
	//Route pour la page d'erreur
	if err != nil {
		mux.HandleFunc("/errors/", func(w http.ResponseWriter, r *http.Request) {
			handlers.RenderError(w, 500, "Can't load data :")
		})
		//log.Fatalf("Impossible de charger les artistes au démarrage : %v", err)
	}
	//log.Printf("DEBUG : Fetch initial → %d artistes récupérés", len(artists))

	cacheData := api.BuildLocations(artists)

	// Route pour la page d'accueil
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.Index(w, r, artists, cacheData.AllLocs, cacheData.ArtistLocs)
		// handlers.Index(w, r)
	})

	/*mux.HandleFunc("/suggestions", func(w http.ResponseWriter, r *http.Request) {
		if err != nil {
			handlers.RenderError(w, 500, "Can't load data :")
			return
		} else {
			handlers.Suggestions(w, r, artists)
		}
	})*/

	// Route pour page 'Artist'
	mux.HandleFunc("/artist/", func(w http.ResponseWriter, r *http.Request) {
		if err != nil || len(artists) == 0 {
			handlers.RenderError(w, 500, "Can't load data :")
			return
		} else {
			handlers.Artist(w, r, artists)
		}
	})

	/*mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		handlers.SearchHandler(w, r, artists)
	})*/

	// Fichiers statiques (CSS, JS, images…)
	fs := http.FileServer(http.Dir("templates/assets"))
	mux.Handle("/assets/", http.StripPrefix("/assets/", fs))

	addr := ":8083"
	log.Printf("Server start → http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
