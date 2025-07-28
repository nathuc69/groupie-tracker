package api

import (
	"encoding/json"
	"net/http"
)

// Relations représente la réponse de /relation/{id}
type Relations struct {
	Index          int                 `json:"index"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// FetchRelations charge les relations depuis l’URL
func FetchRelations(url string) (*Relations, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rel Relations
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	return &rel, nil
}
