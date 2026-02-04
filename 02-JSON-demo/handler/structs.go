package handler

type Coordinates struct {
	Latitude  float64 `json:"lat,omitempty"`
	Longitude float64 `json:"lon,omitempty"`
}

type Location struct {
	Name        string      `json:"name"`
	Postcode    string      `json:"code"`              // annotation names do not need to correspond to internal field names
	Country     string      `json:"country,omitempty"` // 'omitempty' suppresses field in JSON output if it is empty
	Geolocation Coordinates `json:"location"`
}
