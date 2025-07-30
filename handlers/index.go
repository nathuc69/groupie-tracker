package handlers

import (
	"groupie-tracker/api"
	"html/template"
	"net/http"
)

// traitement du template Index, dans tpl
var tpl = template.Must(template.ParseFiles("templates/index.html"))

// Index sert la page d’accueil en récupérant la liste d’artistes
func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	if err := tpl.Execute(w, artists); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
