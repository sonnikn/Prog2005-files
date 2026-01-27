package handlers

import (
	"fmt"
	"net/http"
)

const LINEBREAK = "\n"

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
