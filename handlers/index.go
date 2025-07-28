package handlers

import (
	"groupie-tracker/api"
	"html/template"
	"log"
	"net/http"
)

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func cssClassCard(id int) string {
	if isPrime(id) {
		return "A"
	}
	if id%3 == 0 {
		return "B"
	}
	if id%5 == 0 {
		return "C"
	}
	return "D"
}

// traitement du template Index, dans tpl
// V1
// var tpl = template.Must(template.ParseFiles("templates/index.html"))
// V2 pour varier le style des cards:
var tpl = template.Must(
	template.New("index.html").
		Funcs(template.FuncMap{"cssClassCard": cssClassCard}).
		ParseFiles("templates/index.html"))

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
