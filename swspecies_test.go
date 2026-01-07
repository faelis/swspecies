package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpointValidation(t *testing.T) {
	// Test cases
	tests := []struct {
		name           string
		endpoint       string
		expectedReturn bool
	}{
		{"Valid endpoint", "127.0.0.1:8080", true},
		{"Valid endpoint", "localhost:8081", true},
		{"Valid endpoint", "0.0.0.0:8080", true},
		{"Invalid endpoint (mispelled localhost word)", "localhot:8080", false},
		{"Invalid endpoint (ip with no port)", "10.0.0.1:", false},
		{"Invalid endpoint (port with no ip)", ":8080", false},
		{"Invalid endpoint (no semicolon)", "10.0.0.18080", false},
		{"Invalid port (out of range - low)", "127.0.0.1:0", false},
		{"Invalid port (out of range - high)", "127.0.0.1:65536", false},
		{"Invalid ip (octet out of range)", "10.0.0.256:8080", false},
		{"Invalid ip (too few octets)", "127.0.0:65535", false},
		{"Invalid ip (too many octets)", "127.0.0.1.1:65535", false},
	}

	// Run tests
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ok, _ := endpointValidation(test.endpoint)
			if test.expectedReturn != ok {
				t.Errorf("Expected %q to be %t, got %t\n", test.endpoint, test.expectedReturn, ok)
			}
		})
	}
}

func TestSWHandler(t *testing.T) {
	// Create a request to pass to our handler
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a response recorder to record the response
	recorder := httptest.NewRecorder()
	// Create the handler function
	handler := http.HandlerFunc(SWHandler)

	// Serve the HTTP request to the handler
	handler.ServeHTTP(recorder, req)

	// Check if the status code is what we expect
	if status := recorder.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	// Check if the response body contains the expected ASCII art
	body := recorder.Body.String()
	if !strings.Contains(body, ascii) {
		t.Errorf("Expected response to contain ASCII art, but it did not")
	}

	// Check if the response body contains one of the Star Wars species
	if !sentenceValidation(body) {
		t.Errorf("Expected response to contain one of the Star Wars species, but it did not")
	}
}

func sentenceValidation(body string) bool {
	// Check if the response body contains one of the Star Wars species
	for _, sentence := range species {
		if strings.Contains(body, sentence) {
			return true
		}
	}
	return false
}
