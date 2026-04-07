package handler

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

/*
Handler handling secrets based on direct access of known location.
Downside: The secret location and name needs to be known, which can be a challenge in practice.
*/
func DemoHandlerDirectFileAccess(w http.ResponseWriter, r *http.Request) {

	// Define content type, so browser renders links correctly
	w.Header().Add("content-type", "text/html")

	// FEATURE 1: Reading secrets from file (injected via docker-compose --> see compose.yml file)
	secretFromFile, err := os.ReadFile("/credentials/credential_1.txt")
	if err != nil {
		log.Println("Error when attempting to open file. Error: " + err.Error())
		http.Error(w, "Error when reading file. Error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Storing to variable to return together with secrets from file (see below)
	output := "Secret extracted via file system: " + string(secretFromFile)

	log.Println(output)
	// Write output to client
	_, errResponse := fmt.Fprintf(w, "%v", output)
	// Deal with error if any
	if errResponse != nil {
		http.Error(w, "Error when returning output", http.StatusInternalServerError)
		return
	}

}
