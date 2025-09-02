package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type Coord struct {
	Name string
	Lat  float64
	Lon  float64
}

// décoder la réponse de l’API
type geoapifyResponse struct {
	Features []struct {
		Properties struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"properties"`
	} `json:"features"`
}

func CleanLocationName(name string) string {
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", ", ")
	return name
}

func GeocodeLocation(name, apiKey string) (Coord, error) {

	// construction de l'url complète avec base + paramètres de requête
	// url.Values{} = dictionnaire clé / valeurs de paramètre à insérer dans l'URL

	baseURL := "https://api.geoapify.com/v1/geocode/search"
	params := url.Values{}
	params.Set("text", name)
	params.Set("apiKey", apiKey)
	params.Set("limit", "1")

	// ? = séparateur entre l'URL de base et les paramètres, indispensable pour un URL valide
	// params.Encode() : transforme les paramètres en chaîne d’URL (?text=Paris&apiKey=...).
	// http.Get(url) : envoie la requête HTTP GET.

	url := baseURL + "?" + params.Encode()
	resp, err := http.Get(url)
	if err != nil {
		return Coord{}, err
	}
	defer resp.Body.Close()

	// Après avoir envoyé une requête HTTP à l'API, on récupère une réponse resp de type *http.Response
	// Le corps de cette réponse (resp.body) contient les données JSON qu'on veut convertir en go (geoResp, initialiser à la structure vide de geoapifyResponse)
	// json.NewDecoder(resp.Body) va créer un décodeur JSON qui va lire directement depuis le flux resp.Body
	// La méthode Decode lit le flux JSON et remplit la variable passée par adresse (&geoResp)
	var geoResp geoapifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&geoResp); err != nil {
		return Coord{}, err
	}

	if len(geoResp.Features) == 0 {
		return Coord{}, fmt.Errorf("no results for %s", name)
	}

	return Coord{
		Name: name,
		Lat:  geoResp.Features[0].Properties.Lat,
		Lon:  geoResp.Features[0].Properties.Lon,
	}, nil
}

// encoding/json : pour décoder les réponses JSON renvoyées par Geoapify.
// net/url : pour encoder les paramètres de l’URL correctement.

func BuildStaticMapURL(coords []Coord) string {
	if len(coords) == 0 {
		return ""
	}

	base := "https://maps.geoapify.com/v1/staticmap"
	params := url.Values{}
	params.Set("apiKey", "516cd2fbacbc465cb04c31ac4a3a8674")
	//params.Set("style", "klokantech-basic") // style valide
	params.Set("style", "positron-red")
	params.Set("width", "800")
	params.Set("height", "400")

	for _, c := range coords {
		marker := fmt.Sprintf("lonlat:%f,%f;icon:headphones;color:red;size:medium", c.Lon, c.Lat)
		params.Add("marker", marker)
	}

	return base + "?" + params.Encode()
}
