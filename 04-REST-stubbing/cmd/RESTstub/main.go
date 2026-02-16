package main

import (
	"REST-stub/internal"
	"log"
	"net/http"
	"os"
)

func main() {

	// Define port
	port := os.Getenv("PORT")
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	// Standard http server with reference to stubbed handler
	router := http.NewServeMux()
	// If you want to adapt this, ensure to adjust path for compatibility with project
	router.HandleFunc("/books", internal.StubHandlerBooks)
	// Naturally, you can introduce multiple handlers to emulate different data sources
	router.HandleFunc("/species/occurrences", internal.StubHandlerOccurrences)

	log.Println("Running on port", port)

	err := http.ListenAndServe(":"+port, router)
	if err != nil {
		log.Fatal(err.Error())
	}

}
