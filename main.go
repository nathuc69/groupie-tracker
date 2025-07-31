package main

import (
	"groupie-tracker/api"
	"groupie-tracker/handlers"
	"log"
	"net/http"
)

var artists []api.Artist

func main() {
	var err error
	artists, err = api.FetchArtists("https://groupietrackers.herokuapp.com/api/artists")

	mux := http.NewServeMux()

	// Route pour la page d'accueil
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if err != nil || len(artists) == 0 {
			handlers.RenderError(w, 500, "Can't load data :")
			return
		}
		if r.URL.Path == "/" {
			handlers.Index(w, r, artists)
			return
		}
		handlers.RenderError(w, 404, "Page Not Found, The page you are looking for does not exist.")
		//log.Print(r.Method, " ", http.StatusNotFound, " ", r.URL.Path)
	})

	// Route pour page 'Artist'
	mux.HandleFunc("/artist/", func(w http.ResponseWriter, r *http.Request) {
		if err != nil || len(artists) == 0 {
			handlers.RenderError(w, 500, "Can't load data :")
			return
		} else {
			handlers.Artist(w, r, artists)
		}
	})

	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		handlers.SearchHandler(w, r, artists)
	})

	// Fichiers statiques (CSS, JS, images…)
	fs := http.FileServer(http.Dir("templates/assets"))
	mux.Handle("/assets/", http.StripPrefix("/assets/", fs))

	addr := ":8083"
	log.Printf("Server start → http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
