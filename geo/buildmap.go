package geo

import (
	"fmt"
	"net/url"
)

func BuildStaticMapURL(coords []Coord) string {
	if len(coords) == 0 {
		return ""
	}

	base := "https://maps.geoapify.com/v1/staticmap"
	params := url.Values{}
	params.Set("apiKey", "516cd2fbacbc465cb04c31ac4a3a8674")
	params.Set("style", "klokantech-basic") // style valide
	params.Set("width", "800")
	params.Set("height", "400")

	for _, c := range coords {
		marker := fmt.Sprintf("lonlat:%f,%f;icon:headphones;color:red;size:medium", c.Lon, c.Lat)
		params.Add("marker", marker)
	}

	return base + "?" + params.Encode()
}
