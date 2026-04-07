package handler

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

/*
Handler allowing to inject secret location via environment variable.
Requires invocation via docker.
*/
func DemoHandlerPathViaEnvVariable(w http.ResponseWriter, r *http.Request) {

	// Define content type, so browser renders links correctly
	w.Header().Add("content-type", "text/html")

	// FEATURE 2: Reading information from environment variables
	envKey := "SOME_KEY"

	// Alternative to go.getEnv() - but it checks whether variable is actually present
	variable, present := os.LookupEnv(envKey)

	output := ""
	if present {
		output += "<BR>Variable value for SOME_KEY read from environment: " + variable
		// Print to console for debugging

		secretFromFile, err := os.ReadFile(variable)
		if err != nil {
			log.Println("Error when attempting to open file. Error: " + err.Error())
			http.Error(w, "Error when reading file. Error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		output += "\n and has content '" + string(secretFromFile) + "'."

		// Print to console for debugging
		log.Println(output)

		// Write output to client
		_, errResponse := fmt.Fprintf(w, "%v", output)
		// Deal with error if any
		if errResponse != nil {
			http.Error(w, "Error when returning output", http.StatusInternalServerError)
			return
		}
	} else {
		output += "<BR>Variable SOME_KEY is not present!"
		// Print to console for debugging
		log.Println(output)
		http.Error(w, output, http.StatusInternalServerError)
	}
}
