package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

/*
Entry point handler for map as payload
*/
func MapHandler(w http.ResponseWriter, r *http.Request) {

	// Catch potentially invalid requests via switch statement
	switch r.Method {
	case http.MethodPost:
		handleMapPostRequest(w, r)
	case http.MethodGet:
		handleMapGetRequest(w, r)
	default:
		// Provides descriptive response to the client
		http.Error(w, "REST Method '"+r.Method+"' not supported. Currently only '"+http.MethodGet+
			"' and '"+http.MethodPost+"' are supported.", http.StatusNotImplemented)
		return
	}

}

/*
Dedicated handler for POST requests
*/
func handleMapPostRequest(w http.ResponseWriter, r *http.Request) {

	// Instantiate decoder
	decoder := json.NewDecoder(r.Body)

	// Open-ended map structure
	mp := map[string]any{}

	// Decode location instance --> Alternative: "err := json.NewDecoder(r.Body).Decode(&mp)"
	err := decoder.Decode(&mp)
	if err != nil {
		// TODO: Consider server-side logging
		http.Error(w, "Error during decoding", http.StatusBadRequest)
		return
	}

	// Flat printing
	fmt.Println("Received following POST request with map input:")
	fmt.Println(mp)

	// Pretty printing
	output, err := json.MarshalIndent(mp, "", "  ")
	if err != nil {
		// TODO: Consider server-side logging
		http.Error(w, "Error during pretty printing", http.StatusInternalServerError)
		return
	}

	fmt.Println("Pretty printing:")
	fmt.Println(string(output))

	// TODO: Handle content (e.g., writing to DB, process, etc.)

}

/*
Dedicated handler for GET requests
*/
func handleMapGetRequest(w http.ResponseWriter, r *http.Request) {

	// Exemplary server-side logging (Note this not always the case (performance impact); it depends on system and development stage)
	log.Println("Received GET request for collection.")

	// Create collection (open-ended, untyped value)
	collection := map[string]any{
		"first":  "firstValue",
		"second": 2,
		"third":  3.1,
	}

	// Write content type header (best practice)
	w.Header().Add("content-type", "application/json")

	// Instantiate encoder
	encoder := json.NewEncoder(w)

	// Encode specific content --> Alternative: "err := json.NewEncoder(w).Encode(collection)"
	err := encoder.Encode(collection)
	if err != nil {
		// TODO: Consider server-side logging
		// Typically server caused, since the data originate from the server
		http.Error(w, "Error during encoding", http.StatusInternalServerError)
		return
	}

	// Status code --> will default to 200 if not provided.
}
