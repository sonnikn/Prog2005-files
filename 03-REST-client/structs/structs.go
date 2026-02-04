package structs

type Coords struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

/*
Location struct for received payload
Note that JSON annotations do not need to correspond to internal field names.
JSON annotations are the 'contract' between REST server and REST client, but implementation is independent.
*/
type Loc struct {
	Navn        string `json:"name"`
	Postkode    string `json:"code"`
	Land        string `json:"country"`
	Koordinater Coords `json:"location"`
}
