package api

import (
	"encoding/json"
	"io"
	"net/http"
)

// Artist doit être exporté (majuscule) pour être visible hors du package
type Artist struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	FirstAlbum   string   `json:"firstAlbum"`
	CreationDate int      `json:"creationDate"`
	Image        string   `json:"image"`
	LocationsURL string   `json:"locations"`
	ConcertsURL  string   `json:"concertDates"`
	RelationsURL string   `json:"relations"`
}

func FetchArtists(url string) ([]Artist, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var list []Artist
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	return list, nil
}
