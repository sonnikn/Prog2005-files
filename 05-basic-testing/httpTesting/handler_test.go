package httpTesting

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

/*
Tests handler by actually deploying a temporary test server allowing for
network interaction (engages network stack).

Note: This is the recommended way of http testing if you have a NIC!
*/
func TestUsingNewServer(t *testing.T) {

	// Set up router
	router := http.NewServeMux()
	router.HandleFunc("/path/{parameter1}", helloHandler)

	// ... and launch server
	ts := httptest.NewServer(router) // Creates an actual test server
	defer ts.Close()

	t.Log("Server URL: ", ts.URL) // just to show that there is an actual server running (using the log feature)

	resp, err := http.Get(ts.URL + "/path/subpath") // Make actual HTTP request via NIC
	if err != nil {
		t.Fatalf("Failed to make GET request: %v", err)
	}
	defer resp.Body.Close()

	// Check the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	// Now perform the checks you want ...

	// e.g., Status code
	expectedStatusCode := http.StatusOK
	if resp.StatusCode != expectedStatusCode {
		t.Errorf("Expected status code %d but got %d", expectedStatusCode, resp.StatusCode)
	}
	t.Log("Response status code test passed (", resp.StatusCode, ")")

	// e.g., Content-Type
	expectedContentType := "application/json"
	if resp.Header.Get("Content-Type") != expectedContentType {
		t.Errorf("Expected Content-Type '%s' but got '%s'", expectedContentType, resp.Header.Get("Content-Type"))
	}
	t.Log("Response content type test passed (", resp.Header.Get("Content-Type"), ")")

	// e.g., Content
	expectedContent := `{"message": "Hello, World!"}`
	if string(body) != expectedContent {
		t.Errorf("Expected '%s' but got '%s'", expectedContent, body)
	}
	t.Log("Response content test passed (", string(body), ")")

	// Tear down the test server --> handled by defer
}

/*
Tests the http handler by using direct invocation (does not involve network stack).
*/
func TestUsingRecorder(t *testing.T) {

	// Set up router
	router := http.NewServeMux()
	router.HandleFunc("/path/{parameter1}", helloHandler)
	// ... but never actually launch it (no network)

	req := httptest.NewRequest(http.MethodGet, "http://example.com/path/subpath", nil)
	w := httptest.NewRecorder() // Recorder captures response

	router.ServeHTTP(w, req) // Directly call the handler; no network involvement

	resp := w.Result() // Get the result
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	// omitting the other checks from above ...

	expected := `{"message": "Hello, World!"}`
	if string(body) != expected {
		t.Errorf("Expected '%s' but got '%s'", expected, body)
	}
}

/*
Main is not used in this project; it should be invoked via
*/
func main() {
	fmt.Println("Run `go test` to execute tests.")
}
