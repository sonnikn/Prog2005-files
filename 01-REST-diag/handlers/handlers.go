package handlers

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Constant just for convenience
const LINEBREAK = "\n"

/*
General example handler to showcases access to request content (headers, body, method, parameters, etc.)
*/
func ExampleHandler(w http.ResponseWriter, r *http.Request) {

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

/*
*
Handler matching on fixed pattern (single element)
*/
func DiagHandlerSingle(w http.ResponseWriter, r *http.Request) {

	output := "**Single element pattern matched!**" + LINEBREAK + LINEBREAK

	// Prepares return info with general request information
	output += "Request Information:" + LINEBREAK
	output += "--------------------" + LINEBREAK
	output += "URL (Path): " + r.URL.Path + LINEBREAK
	output += "Path value: " + r.PathValue("p1") + LINEBREAK
	output += "Method: " + r.Method + LINEBREAK

	_, err := fmt.Fprintf(w, "%v", output)
	if err != nil {
		http.Error(w, "Error when returning output", http.StatusInternalServerError)
		return
	}
}

/*
*
Handler matching on fixed pattern (single element), but only on POST requests
*/
func DiagHandlerSinglePost(w http.ResponseWriter, r *http.Request) {

	output := "**Single element pattern for POST method matched!**" + LINEBREAK + LINEBREAK

	// Prepares return info with general request information
	output += "Request Information:" + LINEBREAK
	output += "--------------------" + LINEBREAK
	output += "URL (Path): " + r.URL.Path + LINEBREAK
	output += "Path value: " + r.PathValue("p1") + LINEBREAK
	output += "Method: " + r.Method + LINEBREAK

	_, err := fmt.Fprintf(w, "%v", output)
	if err != nil {
		http.Error(w, "Error when returning output", http.StatusInternalServerError)
		return
	}
}

/*
*
Handler matching on advanced structure with two elements.
*/
func DiagHandlerAdvanced(w http.ResponseWriter, r *http.Request) {

	output := "**Advanced pattern matched!**" + LINEBREAK + LINEBREAK

	// Prepares return info with general request information
	output += "Request Information:" + LINEBREAK
	output += "--------------------" + LINEBREAK
	output += "URL (Path): " + r.URL.Path + LINEBREAK
	output += "Path value 1: " + r.PathValue("p1") + LINEBREAK
	output += "Path value 2: " + r.PathValue("p2") + LINEBREAK
	output += "Method: " + r.Method + LINEBREAK

	_, err := fmt.Fprintf(w, "%v", output)
	if err != nil {
		http.Error(w, "Error when returning output", http.StatusInternalServerError)
		return
	}

}

/*
*
Handler matching wildcard (most general match)
*/
func DiagHandlerWildcard(w http.ResponseWriter, r *http.Request) {

	output := "**Wildcard pattern matched!**" + LINEBREAK + LINEBREAK

	// Prepares return info with general request information
	output += "Request Information:" + LINEBREAK
	output += "--------------------" + LINEBREAK
	output += "URL (Path): " + r.URL.Path + LINEBREAK
	output += "Path value: " + r.PathValue("p1") + LINEBREAK
	output += "Method: " + r.Method + LINEBREAK

	_, err := fmt.Fprintf(w, "%v", output)
	if err != nil {
		http.Error(w, "Error when returning output", http.StatusInternalServerError)
		return
	}

}
