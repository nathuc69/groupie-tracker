package handlers

import (
	"fmt"
	"groupie-tracker/api"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

// Template partagé
var tpl = template.Must(template.ParseFiles("templates/index.html"))

// Index sert la page d’accueil en récupérant la liste d’artistes
func Index(w http.ResponseWriter, r *http.Request, Artists []api.Artist) {
	/*locs, err := api.FetchLocationsSearch("https://groupietrackers.herokuapp.com/api/locations")
	if err != nil {
		RenderError(w, 502, "Unable to load locations")
		return
	}*/

	query := strings.ToLower(r.URL.Query().Get("q"))
	var suggestions []Suggestion

	var artists []string
	var members [][]string
	var locations [][]string
	var firstAlbums []string
	var creationDates []int

	for i := 1; i < len(Artists)-1; i++ {

		//test locations
		Istr := strconv.Itoa(i)
		loc, err := api.FetchLocations("https://groupietrackers.herokuapp.com/api/locations/" + Istr)
		fmt.Println(Artists[i].ID)
		if err != nil {
			RenderError(w, 502, "Unable to load locations")
			return
		}

		locations = append(locations, loc.Locations)
		artists = append(artists, Artists[i].Name)
		members = append(members, Artists[i].Members)
		/*for _, locItem := range locs {
			if locItem.ID == Artists[i].ID {
				locations = append(locations, locItem.Locations...)
				break
			}
		}*/
		firstAlbums = append(firstAlbums, Artists[i].FirstAlbum)
		creationDates = append(creationDates, Artists[i].CreationDate)
	}

	if query != "" {
		for i, a := range artists {
			if strings.Contains(strings.ToLower(a), query) {
				suggestions = append(suggestions, Suggestion{Value: a, Type: "artist/band", Image: Artists[i].Image, ID: Artists[i].ID})
			}
		}
		for i, m := range members {
			if len(m) == 1 {
				fmt.Println(len(m))
				continue
			} else {
				for _, m2 := range m {
					if strings.Contains(strings.ToLower(m2), query) {
						suggestions = append(suggestions, Suggestion{Value: m2, Type: "member", Image: Artists[i].Image, ID: Artists[i].ID})
					}
				}
			}
		}
		for i, l := range locations {
			for _, l2 := range l {
				if strings.Contains(strings.ToLower(l2), query) {
					suggestions = append(suggestions, Suggestion{Value: l2, Type: "location", Image: Artists[i].Image, ID: Artists[i].ID})
				}
			}
			for i, f := range firstAlbums {
				if strings.Contains(strings.ToLower(f), query) {
					suggestions = append(suggestions, Suggestion{Value: f, Type: "first album date", Image: Artists[i].Image, ID: Artists[i].ID})
				}
			}
			for i, c := range creationDates {
				str := strconv.Itoa(c)
				if strings.Contains(strings.ToLower(str), query) {
					suggestions = append(suggestions, Suggestion{Value: str, Type: "creation date", Image: Artists[i].Image, ID: Artists[i].ID})
				}
			}
		}

		tmpl := template.Must(template.ParseFiles("templates/search.html"))
		tmpl.Execute(w, SearchPageData{
			Query:       r.URL.Query().Get("q"),
			Suggestions: suggestions,
		})
	}

	// --- Passe tout au template ---
	data := struct {
		Artists     []api.Artist
		Query       string
		Suggestions []Suggestion
	}{
		Artists:     Artists,
		Query:       r.URL.Query().Get("q"),
		Suggestions: suggestions,
	}

	tpl := template.Must(template.ParseFiles("templates/index.html"))
	tpl.Execute(w, data)
}
