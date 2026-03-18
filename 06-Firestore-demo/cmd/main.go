package main

import (
	"firestore-demo-modularized/handlers"
	"firestore-demo-modularized/internal"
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

	// Create a single client
	client, err := internal.GetFirebaseClient()
	if err != nil {
		log.Fatal(err)
	}

	// Ensure the client is properly closed when the application shuts down.
	defer client.Close()

	// Create a handler instance and inject the Firestore client into it.
	// - The handler does NOT create the client itself
	// - It receives the client from the outside
	handler := &handlers.Handler{
		Client: client,
	}

	// The individual handlers are now attached to the handler that has the inject Firebase client
	router.HandleFunc("/"+structs.Path+"/{id}", handler.HandleMessage)
	router.HandleFunc("/"+structs.Path, handler.HandleMessage)
	router.HandleFunc("/"+structs.Path+"/", handler.HandleMessage) // For POST without ID; the first one did not catch on that one
	log.Printf("Firestore REST service listening on port %s with URL path /%s/ ...\n", addr, structs.Path)
	if errSrv := http.ListenAndServe(addr, router); errSrv != nil {
		panic(errSrv)
	}
}

/*
  Advanced Tasks:
   - Introduce update functionality via PUT and/or PATCH
   - Adapt addDocument and displayDocument function to support custom JSON schema
*/
