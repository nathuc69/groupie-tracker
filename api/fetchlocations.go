package api

import (
	"encoding/json"
	"net/http"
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
