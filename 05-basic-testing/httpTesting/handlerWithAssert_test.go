package httpTesting

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

/*
Variant of 'TestUsingNewServer' with assert package functionality.
*/
func TestWithHttpServerAssert(t *testing.T) {

	// Set up a test server
	router := http.NewServeMux()
	router.HandleFunc("/{parameter1}", helloHandler)

	// launching the test server
	ts := httptest.NewServer(router)
	defer ts.Close()

	t.Log("Test server URL:", ts.URL)

	// Perform a request/invocation
	resp, err := http.Get(ts.URL + "/subpath")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	// Check the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("Response body:", string(body))

	// Show the simplified checks with assert (original checks commented) ...

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	/*expectedStatusCode := http.StatusOK
	if resp.StatusCode != expectedStatusCode {
		t.Errorf("Expected %d, got %d", expectedStatusCode, resp.StatusCode)
	}*/
	t.Log("Response status code test passed (", resp.StatusCode, ")")

	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))
	/*expectedContentType := "application/json"
	if resp.Header.Get("Content-Type") != expectedContentType {
		t.Errorf("Expected %s, got %s", expectedContentType, resp.Header.Get("Content-Type"))
	}*/
	t.Log("Response content type test passed (", resp.Header.Get("Content-Type"), ")")

	assert.Equal(t, "{\"message\": \"Hello, World!\"}", string(body))
	/*expectedContent := "{\"message\": \"Hello, World!\"}"
	if string(body) != expectedContent {
		t.Errorf("Expected %s, got %s", expectedContent, string(body))
	}*/
	t.Log("Response content test passed (", string(body), ")")

	// Tear down the test server --> handled by defer
}
