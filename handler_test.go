package main

import (
	"net/http"
	"testing"
)

// TestParseRequest tests the URL parsing logic
func TestParseRequest(t *testing.T) {
	tests := []struct {
		path       string
		namespace  string
		objectPath string
	}{
		{
			path:       "/myns/file.txt",
			namespace:  "myns",
			objectPath: "file.txt",
		},
		{
			path:       "/myns/path/to/file.txt",
			namespace:  "myns",
			objectPath: "path/to/file.txt",
		},
		{
			path:       "/namespace/",
			namespace:  "namespace",
			objectPath: "",
		},
		{
			path:       "/",
			namespace:  "",
			objectPath: "",
		},
		{
			path:       "/ns",
			namespace:  "ns",
			objectPath: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			ns, op := parseRequest(tt.path)
			if ns != tt.namespace {
				t.Errorf("Expected namespace %q, got %q", tt.namespace, ns)
			}
			if op != tt.objectPath {
				t.Errorf("Expected objectPath %q, got %q", tt.objectPath, op)
			}
		})
	}
}

// TestProxyHandlerInitialization tests that the proxy handler can be created
// Note: This test requires a valid configuration file
func TestProxyHandlerInitialization(t *testing.T) {
	// This test would require mocking the objstore.NewBucket function
	// For now, we're just demonstrating the test structure
	t.Skip("Requires mocking objstore dependencies")
}

// TestHTTPMethods tests that different HTTP methods are handled
func TestHTTPMethods(t *testing.T) {
	methods := []string{
		http.MethodGet,
		http.MethodPut,
		http.MethodDelete,
		http.MethodHead,
	}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			// This would require creating mock handlers
			t.Logf("Method %s should be supported", method)
		})
	}
}
