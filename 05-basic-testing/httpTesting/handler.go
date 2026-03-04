package httpTesting

import "net/http"

/*
Sample handler that returns a simple JSON response
*/
func helloHandler(w http.ResponseWriter, r *http.Request) {

	// Potentially trigger error if wrong path
	if r.PathValue("parameter1") != "subpath" {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	// Engage in operation
	switch r.Method {
	case http.MethodGet:
		// Needs to be set before writing status code!
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Hello, World!"}`))
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

}

/*
Unused handler - consider developing tests for this one ...
*/
func unusedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`Some random string content`))
}
