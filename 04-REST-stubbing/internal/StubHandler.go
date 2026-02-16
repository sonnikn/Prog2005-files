package internal

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

/*
Reads a given file and returns content as byte array.
*/
func ParseFile(filename string) []byte {
	file, e := os.ReadFile(filename)
	if e != nil {
		fmt.Printf("File error: %v\n", e)
		os.Exit(1)
	}
	return file
}

/*
Responds with fixed JSON output sourced from provided file.
*/
func StubHandlerBooks(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		log.Println("Received " + r.Method + " request on Books stub handler. Returning mocked information.")
		w.Header().Add("content-type", "application/json")
		output := ParseFile("./res/books.json")
		_, err := fmt.Fprint(w, string(output))
		if err != nil {
			log.Println("Error when returning stubbed content: ", err)
			return
		}
	default:
		http.Error(w, "Method not supported", http.StatusNotImplemented)
		return
	}
}

/*
Responds with fixed JSON output sourced from provided file.
*/
func StubHandlerCountries(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		log.Println("Received " + r.Method + " request on Countries stub handler. Returning mocked information.")
		w.Header().Add("content-type", "application/json")
		output := ParseFile("./res/countries.json")
		_, err := fmt.Fprint(w, string(output))
		if err != nil {
			log.Println("Error when returning stubbed content: ", err)
			return
		}
	default:
		http.Error(w, "Method not supported", http.StatusNotImplemented)
		return
	}
}

/*
Responds with fixed JSON output sourced from provided file.
*/
func StubHandlerOccurrences(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		log.Println("Received " + r.Method + " request on Occurrences stub handler. Returning mocked information.")
		w.Header().Add("content-type", "application/json")
		output := ParseFile("./res/occurrences.json")
		_, err := fmt.Fprint(w, string(output))
		if err != nil {
			log.Println("Error when returning stubbed content: ", err)
			return
		}
	default:
		http.Error(w, "Method not supported", http.StatusNotImplemented)
		return
	}
}
