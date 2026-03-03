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

Note: This is the recommended way of http testing!
*/
func TestUsingNewServer(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(helloHandler)) // Creates an actual test server
	defer ts.Close()

	t.Log("Server URL: ", ts.URL) // just to show that there is an actual server running (using the log feature)

	resp, err := http.Get(ts.URL) // Make actual HTTP request via NIC
	if err != nil {
		t.Fatalf("Failed to make GET request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	expected := `{"message": "Hello, World!"}`
	if string(body) != expected {
		t.Errorf("Expected '%s' but got '%s'", expected, body)
	}
}

/*
Tests the http handler by using direct invocation (does not involve network stack).
As an additional limitation, it does not allow for advanced URL path checks.
*/
func TestUsingRecorder(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
	w := httptest.NewRecorder() // Recorder captures response

	helloHandler(w, req) // Directly call the handler; no network involvement

	resp := w.Result() // Get the result
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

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
