package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Coordinates struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lon"`
}

type Location struct {
	Name        string      `json:"name"`
	Postcode    string      `json:"postcode"`
	Country     string      `json:"country"`
	Geolocation Coordinates `json:"geolocation"`
}

func main() {

	// THIS DEMO SHOWS THE USE OF MARSHALLING AND UNMARSHALLING OF LOCAL DATA; FOR STREAMING CHECK 02-JSON-demo.

	// First, a Golang struct is marshalled/encoded into JSON (Go struct --> JSON)

	// Create populated instance of struct that will be encoded
	location := Location{Name: "Gjøvik", Postcode: "2815", Country: "Norway", Geolocation: Coordinates{Latitude: 60.7847024, Longitude: 10.6891797}}

	fmt.Println("Prepopulated Go struct used as input:")
	fmt.Println(location)
	fmt.Println("=======================================")

	// ENCODE as JSON byte array
	fmt.Println("Marshalling (encoding) of Go struct as JSON ...")
	jsonEncodedData, err := json.Marshal(location)
	if err != nil {
		log.Fatal("Error when marshalling:", err)
	}

	fmt.Println("Generated JSON output: ")
	fmt.Println(string(jsonEncodedData))
	fmt.Println("=======================================")

	fmt.Println("ENCODING COMPLETED; NOW TURNING TO DECODING ...")
	fmt.Println("=======================================")

	// Now, the JSON data (jsonEncodedData) is unmarshalled/decoded into a new struct (JSON --> Struct)

	// Creating new instance of struct to be populated with JSON-encoded data
	newLocation := Location{}

	// DECODE JSON byte array into struct
	fmt.Println("Unmarshalling (decoding) of JSON into Go struct ...")
	err2 := json.Unmarshal(jsonEncodedData, &newLocation)
	if err2 != nil {
		log.Fatal("Error when marshalling:", err)
	}

	fmt.Println("Generated Go struct:")
	fmt.Println(newLocation)
	fmt.Println("=======================================")
	fmt.Println("DECODING IS COMPLETED")
}
