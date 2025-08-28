package api

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
)

// Locations représente la réponse de /locations/{id}
type Locations struct {
	Index     int      `json:"index"`
	Locations []string `json:"locations"`
}

// FetchLocations charge les lieux depuis l’URL
func FetchLocations(url string) (*Locations, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var loc Locations
	if err := json.NewDecoder(resp.Body).Decode(&loc); err != nil {
		return nil, err
	}
	return &loc, nil
}

type Data struct {
	AllLocs    []string
	ArtistLocs map[int][]string
}

// BuildLocations récupère et trie les lieux (par pays puis alphabétique)
// seen sert à éviter les doublons dans allLocs, si c'est true, on n'ajoute pas le lieu dans allLocs
func BuildLocations(artists []Artist) *Data {
	allLocs := []string{}
	artistLocs := make(map[int][]string)
	seen := make(map[string]bool)

	// Récupération des lieux, si elle échoue pour un artiste on passe au suivant
	for _, a := range artists {
		locs, err := FetchLocations(a.LocationsURL)
		if err != nil {
			continue
		}
		// Associe l'ID de l'artiste à sa liste de lieux dans la map artistLocs
		// Utilise Seen pour vérifier si on a déjà vu le lieu, si jamais vu on l'ajoute à allLocs
		artistLocs[a.ID] = locs.Locations
		for _, l := range locs.Locations {
			if !seen[l] {
				seen[l] = true
				allLocs = append(allLocs, l)
			}
		}
	}

	// Tri par pays, puis alphabétique à l’intérieur du pays
	// La fonction de comparaison doit retourner true si l'élément à la position i doit venir avant celui à la position j
	sort.Slice(allLocs, func(i, j int) bool {
		partsI := strings.Split(allLocs[i], "-")
		partsJ := strings.Split(allLocs[j], "-")

		countryI := strings.TrimSpace(partsI[len(partsI)-1])
		countryJ := strings.TrimSpace(partsJ[len(partsJ)-1])

		if countryI == countryJ {
			return allLocs[i] < allLocs[j] // même pays → tri alphabétique
		}
		return countryI < countryJ // sinon → tri par pays
	})

	return &Data{
		AllLocs:    allLocs,
		ArtistLocs: artistLocs,
	}
}
