package api

import (
	"encoding/json"
	"net/http"
)

// Dates représente la réponse de /dates/{id}
type Dates struct {
	Index int      `json:"index"`
	Dates []string `json:"dates"`
}

// FetchDates charge les dates depuis l’URL
func FetchDates(url string) (*Dates, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var d Dates
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return nil, err
	}
	return &d, nil
}
