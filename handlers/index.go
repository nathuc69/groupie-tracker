package handlers

import (
	"groupie-tracker/api"
	"html/template"
	"log"
	"net/http"
)

// Template partagé
//var tpl = template.Must(template.ParseFiles("templates/index.html"))

// Index sert la page d’accueil en récupérant la liste d’artistes
/*func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	if err := tpl.Execute(w, artists); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}*/

func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Print(err.Error())
		RenderError(w, 404, "Page Not Found, The page you are looking for does not exist.")
		log.Print(r.Method, " ", http.StatusNotFound, " ", r.URL.Path)
		return
	}
	err = tmpl.Execute(w, artists)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Print(r.Method, " ", http.StatusInternalServerError, " ", r.URL.Path)
		return
	}
	log.Print(r.Method, " ", 200, " ", r.URL.Path)
}
