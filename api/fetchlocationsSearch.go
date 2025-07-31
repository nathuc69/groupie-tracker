package api

import (
	"encoding/json"
	"net/http"
)

type LocationIndexItem struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

type LocationsResponse struct {
	Index []LocationIndexItem `json:"index"`
}

func FetchLocationsSearch(url string) ([]LocationIndexItem, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var locResp LocationsResponse
	if err := json.NewDecoder(resp.Body).Decode(&locResp); err != nil {
		return nil, err
	}
	return locResp.Index, nil
}
