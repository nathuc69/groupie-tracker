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
	if err != nil {
		log.Fatalf("Can't load artists' data : %v", err)
	}

	mux := http.NewServeMux()

	// Route principale 'Index'
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.Index(w, r, artists)
	})

	// Route pour page 'Artist'
	mux.HandleFunc("/artist/", func(w http.ResponseWriter, r *http.Request) {
		handlers.Artist(w, r, artists)
	})

	// Fichiers statiques (CSS, JS, images…)
	fs := http.FileServer(http.Dir("templates/assets"))
	mux.Handle("/assets/", http.StripPrefix("/assets/", fs))

	addr := ":8083"
	log.Printf("Server start → http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
