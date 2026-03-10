package main

import (
	"firestore-demo-modularized/handlers"
	"firestore-demo-modularized/structs"
	"log"
	"net/http"
	"os"
)

/*
This server shows an example of how to interact with Firebase directly, including
storing and retrieval of content.

This example is fully modularized and showcases the use of central DB connection management.
*/

func main() {

	// Make it Heroku-compatible
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port

	router := http.NewServeMux()

	router.HandleFunc("/"+structs.Path+"/{id}", handlers.HandleMessage)
	router.HandleFunc("/"+structs.Path, handlers.HandleMessage)
	router.HandleFunc("/"+structs.Path+"/", handlers.HandleMessage) // For POST without ID; the first one did not catch on that one
	log.Printf("Firestore REST service listening on port %s with URL path /%s/ ...\n", addr, structs.Path)
	if errSrv := http.ListenAndServe(addr, router); errSrv != nil {
		panic(errSrv)
	}
}

/*
  Advanced Tasks:
   - Introduce update functionality via PUT and/or PATCH
   - Introduce delete functionality
   - Adapt addDocument and displayDocument function to support custom JSON schema
*/
