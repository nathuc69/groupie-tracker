package handlers

import (
	"groupie-tracker/api"
	"html/template"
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
/*---------------------------------------------------------------------*/
var tpl = template.Must(
	template.New("index.html").
		Funcs(template.FuncMap{"cssClassCard": cssClassCard}).
		ParseFiles("templates/index.html"))

/*---------------------------------------------------------------------*/

// Index sert la page d’accueil en récupérant la liste d’artistes
func Index(w http.ResponseWriter, r *http.Request, artists []api.Artist) {
	if err := tpl.Execute(w, artists); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
