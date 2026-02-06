package main

import (
	"01-REST-diag/handlers"
	"log"
	"net/http"
	"os"
)

func main() {

	// Extract PORT variable from the OS environment variables
	port := os.Getenv("PORT")

	// Override port with default port if not provided (e.g., local deployment)
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	// Instantiate the router
	router := http.NewServeMux()

	// Assign path for diagnostics handlers with different patterns

	// Fixed path (only responds to this specific path)
	// Note: If uncommenting this, it requires commenting of 3rd entry, since method-specific patterns have priority (see Readme)
	//router.HandleFunc("/diag/fixedPath", handlers.ExampleHandler)
	// specific simple path value pattern (single element)
	router.HandleFunc("/diag/{p1}", handlers.DiagHandlerSingle)
	// same pattern, but only for POST methods
	router.HandleFunc("POST /diag/{p1}", handlers.DiagHandlerSinglePost)
	// advanced pattern (multiple elements with interleaved fixed parts)
	router.HandleFunc("/diag/{p1}/someElement/{p2}", handlers.DiagHandlerAdvanced)
	// wild card (open-ended path value)
	router.HandleFunc("/diag/{p1...}", handlers.DiagHandlerWildcard)

	// Start HTTP server
	log.Println("Starting server on port " + port + " ...")
	log.Fatal(http.ListenAndServe(":"+port, router))
}
