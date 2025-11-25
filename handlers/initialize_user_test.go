package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// Unit test for initialize user rest api
func TestInitializeUser(t *testing.T) {
	// Set the algorithm to "sliding-window" via environment variable
	// This simulates the runtime configuration used in the handler
	os.Setenv("RATE_LIMIT_ALGORITHM", "sliding-window")

	// Prepare the request body with rate limit and window size
	body := RequestBody{Rate: 2, TimeWindow: 5}

	// Encode the request body to JSON and write it to a buffer
	buf := new(bytes.Buffer)
	json.NewEncoder(buf).Encode(body)

	// Create a new HTTP POST request to /user with the JSON body
	req := httptest.NewRequest(http.MethodPost, "/user", buf)

	// Create a ResponseRecorder to capture the response
	w := httptest.NewRecorder()

	// Call the handler directly with the request and recorder
	InitializeUser(w, req)

	// Check if the response returned a 200 OK status code
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", w.Code)
	}

	// Decode the response body into the ResponseBody struct
	var resp ResponseBody
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Assert that a user ID was returned (non-empty string)
	if resp.Id == "" {
		t.Errorf("Expected non-empty user ID")
	}
}
