package main

import (
	"01-REST-diag/handlers"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

const LINEBREAK = "\n"

/*
General example handler to showcases access to request content (headers, body, method, parameters, etc.)
*/
func exampleHandler(w http.ResponseWriter, r *http.Request) {

	// Prepares return info with general request information
	output := "Request Information:" + LINEBREAK
	output += "--------------------" + LINEBREAK
	output += "URL (Path): " + r.URL.Path + LINEBREAK
	output += "Path value: " + r.PathValue("p1") + LINEBREAK
	output += "Method: " + r.Method + LINEBREAK
	output += "URL Parameters: " + LINEBREAK

	// Decompose parameters only if present
	if len(r.URL.RawQuery) != 0 {
		output += " Raw parameter content: " + r.URL.RawQuery + LINEBREAK

		output += "Decomposed parameters: " + LINEBREAK
		// Print individual parameters (here, they are decomposed as key-value pairs)
		for parKey, parVal := range r.URL.Query() {
			output += "- " + parKey + "=" + strings.Join(parVal, ",") + LINEBREAK
		}
	}

	// Append http headers received
	output += LINEBREAK + "Headers:" + LINEBREAK
	for key, values := range r.Header {
		// Print all values for a given key
		for _, value := range values {
			output += key + ": " + value + LINEBREAK
		}
	}

	// Append body of request (where existing)
	content, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error parsing request body.", http.StatusInternalServerError)
		return
	}

	output += LINEBREAK + "Body:" + LINEBREAK
	output += string(content)

	// For all options for Printf see https://yourbasic.org/golang/fmt-printf-reference-cheat-sheet/
	_, err = fmt.Fprintf(w, "%v", output)
	if err != nil {
		http.Error(w, "Error when returning output", http.StatusInternalServerError)
		return
	}

}

func main() {

	// Extract PORT variable from the environment variables
	port := os.Getenv("PORT")

	// Override port with default port if not provided (e.g. local deployment)
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	// Instantiate the router
	router := http.NewServeMux()

	// Assign path for diagnostics handlers with different patterns

	// Fixed path (only responds to this specific path)
	// Note: If uncommenting this, it requires commenting of 3rd entry, since method-specific patterns have priority (see Readme)
	//router.HandleFunc("/diag/fixedPath", diagHandler)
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
