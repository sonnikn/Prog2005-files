package handlers

import (
	"encoding/json"
	"errors"
	"firestore-demo-modularized/structs"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

// Handler holds shared dependencies
type Handler struct {
	Client *firestore.Client
}

// atomic counter (safe for concurrent use)
var ct atomic.Int64

// ----------- POST /messages -----------
func (h *Handler) addDocument(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	log.Printf("Received %s request", r.Method)

	var s structs.Student
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// basic validation (adjust as needed)
	if s.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	s.Created = time.Now()
	s.Ct = int(ct.Add(1))

	ctx := r.Context()

	ref, _, err := h.Client.Collection(structs.CollectionName).Add(ctx, s)
	if err != nil {
		log.Printf("Failed to add document: %v", err)
		http.Error(w, "Failed to store document", http.StatusInternalServerError)
		return
	}

	log.Printf("Document created with ID: %s", ref.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"id": ref.ID,
	})
}

// ----------- GET /messages or /messages/{id} -----------
func (h *Handler) getDocument(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received %s request", r.Method)

	id := r.PathValue("id")
	ctx := r.Context()

	w.Header().Set("Content-Type", "application/json")

	// ----------- GET ALL -----------
	if id == "" {
		iter := h.Client.Collection(structs.CollectionName).Documents(ctx)
		defer iter.Stop()

		var results []map[string]interface{}

		for {
			doc, err := iter.Next()
			if errors.Is(err, iterator.Done) {
				break
			}
			if err != nil {
				log.Printf("Error iterating documents: %v", err)
				http.Error(w, "Error retrieving data", http.StatusInternalServerError)
				return
			}

			results = append(results, doc.Data())
		}

		_ = json.NewEncoder(w).Encode(results)
		return
	}

	// ----------- GET ONE -----------
	doc, err := h.Client.Collection(structs.CollectionName).Doc(id).Get(ctx)
	if err != nil {
		log.Printf("Error retrieving document %s: %v", id, err)
		http.Error(w, "Document not found", http.StatusNotFound)
		return
	}

	_ = json.NewEncoder(w).Encode(doc.Data())
}

// ----------- DELETE /messages or /messages/{id} -----------
func (h *Handler) deleteDocument(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received %s request", r.Method)

	id := r.PathValue("id")
	ctx := r.Context()

	// ----------- DELETE ALL -----------
	if id == "" {
		iter := h.Client.Collection(structs.CollectionName).Documents(ctx)
		defer iter.Stop()

		for {
			doc, err := iter.Next()
			if errors.Is(err, iterator.Done) {
				break
			}
			if err != nil {
				log.Printf("Error iterating documents: %v", err)
				http.Error(w, "Error deleting documents", http.StatusInternalServerError)
				return
			}

			if _, err := doc.Ref.Delete(ctx); err != nil {
				log.Printf("Error deleting document: %v", err)
				http.Error(w, "Error deleting document", http.StatusInternalServerError)
				return
			}
		}

		w.WriteHeader(http.StatusNoContent)
		return
	}

	// ----------- DELETE ONE -----------
	_, err := h.Client.Collection(structs.CollectionName).Doc(id).Delete(ctx)
	if err != nil {
		log.Printf("Error deleting document %s: %v", id, err)
		http.Error(w, "Error deleting document", http.StatusInternalServerError)
		return
	}

	log.Printf("Deleted document %s", id)
	w.WriteHeader(http.StatusNoContent)
}

// ----------- MAIN HANDLER ENTRY -----------
func (h *Handler) HandleMessage(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.addDocument(w, r)
	case http.MethodGet:
		h.getDocument(w, r)
	case http.MethodDelete:
		h.deleteDocument(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
