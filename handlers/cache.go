package handlers

import (
	"groupie-tracker/api"
	"sort"
	"strings"
)

// Data contient le cache des lieux
type Data struct {
	AllLocs    []string
	ArtistLocs map[int][]string
}

// BuildLocations récupère et trie les lieux (par pays puis alphabétique)
func BuildLocations(artists []api.Artist) *Data {
	allLocs := []string{}
	artistLocs := make(map[int][]string)
	seen := make(map[string]bool)

	for _, a := range artists {
		locs, err := api.FetchLocations(a.LocationsURL)
		if err != nil {
			continue
		}
		artistLocs[a.ID] = locs.Locations
		for _, l := range locs.Locations {
			if !seen[l] {
				seen[l] = true
				allLocs = append(allLocs, l)
			}
		}
	}

	// Tri par pays, puis alphabétique à l’intérieur du pays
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
