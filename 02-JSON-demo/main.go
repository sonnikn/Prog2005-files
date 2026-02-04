package main

import (
	"02-JSON-demo/handler"
	"log"
	"net/http"
	"os"
)

func main() {

	// Handle port assignment (either based on environment variable, or local override)
	port := os.Getenv("PORT")
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	// Instantiate new router
	router := http.NewServeMux()

	// Set up and attach handler endpoints to router
	router.HandleFunc(handler.DEFAULT_PATH, handler.EmptyHandler)
	router.HandleFunc(handler.LOCATION_PATH, handler.LocationHandler)
	router.HandleFunc(handler.COLLECTION_PATH, handler.MapHandler)

	// Start server
	log.Println("Starting server on port " + port + " ...")
	log.Fatal(http.ListenAndServe(":"+port, router))

}
