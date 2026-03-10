package handlers

import (
	"encoding/json"
	"errors"
	"firestore-demo-modularized/internal"
	"firestore-demo-modularized/structs"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"google.golang.org/api/iterator"
)

// Message counter to produce some variation in content
var ct = 0

/*
Reads a string from the body in plain-text and sends it to Firestore to be registered as a document.
*/
func addDocument(w http.ResponseWriter, r *http.Request) {

	log.Println("Received " + r.Method + " request.")

	// very generic way of reading body; should be customized to specific use case
	content, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Reading payload from body failed.")
		http.Error(w, "Reading payload failed.", http.StatusInternalServerError)
		return
	}
	log.Println("Received request to add document for content ", string(content))
	if len(string(content)) == 0 {
		log.Println("Content appears to be empty.")
		http.Error(w, "Your payload (to be stored as document) appears to be empty. Ensure to terminate URI with /.", http.StatusBadRequest)
		return
	} else {
		// Add element in embedded structure.
		// Note: this structure is defined by the client, not the server!; it exemplifies the use of a complex structure
		// and illustrates how you can use Firestore features such as Firestore timestamps.
		s := structs.Student{}
		err := json.Unmarshal(content, &s)
		if err != nil {
			log.Println("Error unmarshalling payload.")
			http.Error(w, "Error unmarshalling payload.", http.StatusInternalServerError)
			return
		}
		// Update timestamp
		s.Created = time.Now()
		// Counter for this particular entry
		s.Ct = ct

		// Get Firebase client
		client, err := internal.GetFirebaseClient()
		if err != nil {
			log.Println("Error getting Firebase client: " + err.Error())
			http.Error(w, "Error establishing database connection.", http.StatusInternalServerError)
			return
		}
		// Ensure Firebase client is properly closed
		defer func() {
			errClose := client.Close()
			if errClose != nil {
				log.Fatal("Closing of the Firebase client failed. Error:", errClose)
			}
		}()

		// Add entry to database
		id, _, err2 := client.Collection(structs.CollectionName).Add(internal.GetFirebaseContext(), s)

		/* Alternatively, you can directly encode data structures:
		Example:
			id, _, err2 := client.Collection(collection).Add(ctx, map[string]interface{}{
					"content": string(content),           // this is self-defined and embeds the content passed by the client
					"ct":      ct,                        // a self-defined counter (as an example for an additional field if useful)
					"time":    firestore.ServerTimestamp, // exemplifying Firestore features
				})
		*/

		ct++
		if err2 != nil {
			// Error handling
			log.Println("Error when adding document " + string(content) + ", Error: " + err2.Error())
			http.Error(w, "Error when adding document "+string(content)+", Error: "+err2.Error(), http.StatusBadRequest)
			return
		} else {
			// Returns document ID in body
			log.Println("Document added to collection. Identifier of returned document: " + id.ID)
			http.Error(w, id.ID, http.StatusCreated)
			return
		}
	}
}

func getDocument(w http.ResponseWriter, r *http.Request) {

	log.Println("Received " + r.Method + " request.")

	messageId := r.PathValue("id")

	if messageId == "" {
		log.Println("Returning all students.")

		// Get Firebase client
		client, err := internal.GetFirebaseClient()
		if err != nil {
			log.Println("Error getting Firebase client: " + err.Error())
			http.Error(w, "Error establishing database connection.", http.StatusInternalServerError)
			return
		}
		// Ensure Firebase client is properly closed
		defer func() {
			errClose := client.Close()
			if errClose != nil {
				log.Fatal("Closing of the Firebase client failed. Error:", errClose)
			}
		}()

		// Retrieve iterator over DB collection
		iter := client.Collection(structs.CollectionName).Documents(internal.GetFirebaseContext())

		for {
			doc, err := iter.Next()
			if errors.Is(err, iterator.Done) {
				break
			}

			if err != nil {
				log.Println("Error iterating document. Error: " + err.Error())
				http.Error(w, "Error accessing data.", http.StatusInternalServerError)
				return
			}

			rawContent := doc.Data()
			s, err := json.Marshal(rawContent)
			if err != nil {
				log.Println("Error marshalling payload. Error: " + err.Error())
				http.Error(w, "Error marshalling payload.", http.StatusInternalServerError)
				return
			}
			_, err = fmt.Fprintln(w, string(s))
			if err != nil {
				log.Println("Error sending payload to client. Error: " + err.Error())
				http.Error(w, "Error sending payload to client.", http.StatusInternalServerError)
				return
			}
		}

	} else {
		log.Println("Returning specific student.")

		// Get Firebase client
		client, err := internal.GetFirebaseClient()
		if err != nil {
			log.Println("Error getting Firebase client: " + err.Error())
			http.Error(w, "Error establishing database connection.", http.StatusInternalServerError)
			return
		}
		// Ensure Firebase client is properly closed
		defer func() {
			errClose := client.Close()
			if errClose != nil {
				log.Fatal("Closing of the Firebase client failed. Error:", errClose)
			}
		}()

		res := client.Collection(structs.CollectionName).Doc(messageId)

		doc, err := res.Get(internal.GetFirebaseContext())
		if err != nil {
			log.Println("Error getting document from database. Error: " + err.Error())
			http.Error(w, "Error getting document from database.", http.StatusInternalServerError)
			return
		}

		rawContent := doc.Data()
		s, err := json.Marshal(rawContent)
		if err != nil {
			log.Println("Error marshalling payload. Error: " + err.Error())
			http.Error(w, "Error marshalling payload.", http.StatusInternalServerError)
			return
		}

		_, err1 := fmt.Fprintln(w, string(s))
		if err1 != nil {
			log.Println("Error sending payload to client. Error: " + err1.Error())
			http.Error(w, "Error sending payload to client.", http.StatusInternalServerError)
			return
		}
	}

}

/*
Deletes student from Firestore DB. Variably supports deletion of all student or specific one, with unique
identifier provided as part of path.
*/
func deleteDocument(w http.ResponseWriter, r *http.Request) {
	log.Println("Received " + r.Method + " request.")

	messageId := r.PathValue("id")

	if messageId == "" {
		log.Println("Deleting all students.")

		// Get Firebase client
		client, err := internal.GetFirebaseClient()
		if err != nil {
			log.Println("Error getting Firebase client: " + err.Error())
			http.Error(w, "Error establishing database connection.", http.StatusInternalServerError)
			return
		}
		// Ensure Firebase client is properly closed
		defer func() {
			errClose := client.Close()
			if errClose != nil {
				log.Fatal("Closing of the Firebase client failed. Error:", errClose)
			}
		}()

		it := client.Collection(structs.CollectionName).Documents(internal.GetFirebaseContext())

		for {
			doc, err := it.Next()
			if errors.Is(err, iterator.Done) {
				break
			}

			log.Println("Deleting document ", doc.Data())

			_, err2 := doc.Ref.Delete(internal.GetFirebaseContext())
			if err2 != nil {
				log.Println("Error deleting document from database. Error: " + err.Error())
				http.Error(w, "Error deleting document from database.", http.StatusInternalServerError)
				return
			}

		}

	} else {
		log.Println("Deleting specific student: " + messageId)

		// Get Firebase client
		client, err := internal.GetFirebaseClient()
		if err != nil {
			log.Println("Error getting Firebase client: " + err.Error())
			http.Error(w, "Error establishing database connection.", http.StatusInternalServerError)
			return
		}
		// Ensure Firebase client is properly closed
		defer func() {
			errClose := client.Close()
			if errClose != nil {
				log.Fatal("Closing of the Firebase client failed. Error:", errClose)
			}
		}()
		_, err2 := client.Collection(structs.CollectionName).Doc(messageId).Delete(internal.GetFirebaseContext())
		if err2 != nil {
			log.Println("Error deleting document from database. Error: " + err2.Error())
			http.Error(w, "Error deleting document from database.", http.StatusInternalServerError)
			return
		}

		log.Println("Deleted student " + messageId)
		http.Error(w, "Deleted student.", http.StatusNoContent)
		return
	}
}

/*
Handler for all message-related operations
*/
func HandleMessage(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addDocument(w, r)
	case http.MethodGet:
		getDocument(w, r)
	case http.MethodDelete:
		deleteDocument(w, r)
	default:
		log.Println("Unsupported request method " + r.Method)
		http.Error(w, "Unsupported request method "+r.Method, http.StatusMethodNotAllowed)
		return
	}
}
