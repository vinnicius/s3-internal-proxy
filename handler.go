package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/thanos-io/objstore"
)

// ProxyHandler handles HTTP requests and redirects them to the object store
type ProxyHandler struct {
	bucket objstore.Bucket
}

// NewProxyHandler creates a new proxy handler with the given configuration file
func NewProxyHandler(configPath string) (*ProxyHandler, error) {
	// Read configuration file
	configData, err := LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	// Create bucket from configuration
	bucket, err := objstore.NewBucket(context.Background(), configData, "s3-internal-proxy")
	if err != nil {
		return nil, fmt.Errorf("failed to create bucket: %w", err)
	}

	return &ProxyHandler{
		bucket: bucket,
	}, nil
}

// ServeHTTP handles incoming HTTP requests
func (ph *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Parse namespace and object path from the URL
	namespace, objectPath := parseRequest(r.URL.Path)

	if namespace == "" {
		http.Error(w, "Invalid request path, expected /<namespace>/...", http.StatusBadRequest)
		return
	}

	// Construct the full object path with namespace as prefix
	fullPath := path.Join(namespace, objectPath)

	// Handle different HTTP methods
	switch r.Method {
	case http.MethodGet:
		ph.handleGet(w, r, fullPath)
	case http.MethodPut:
		ph.handlePut(w, r, fullPath)
	case http.MethodDelete:
		ph.handleDelete(w, r, fullPath)
	case http.MethodHead:
		ph.handleHead(w, r, fullPath)
	default:
		http.Error(w, fmt.Sprintf("Method %s not supported", r.Method), http.StatusMethodNotAllowed)
	}
}

// parseRequest extracts namespace and object path from URL path
// Expected format: /<namespace>/path/to/object
func parseRequest(urlPath string) (namespace string, objectPath string) {
	// Remove leading slash
	path := strings.TrimPrefix(urlPath, "/")

	// Split by first slash to get namespace
	parts := strings.SplitN(path, "/", 2)

	if len(parts) == 0 || parts[0] == "" {
		return "", ""
	}

	namespace = parts[0]

	if len(parts) == 2 {
		objectPath = parts[1]
	}

	return namespace, objectPath
}

// handleGet retrieves an object from the bucket
func (ph *ProxyHandler) handleGet(w http.ResponseWriter, r *http.Request, objectPath string) {
	ctx := r.Context()

	reader, err := ph.bucket.Get(ctx, objectPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get object: %v", err), http.StatusInternalServerError)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", "application/octet-stream")
	if _, err := io.Copy(w, reader); err != nil {
		http.Error(w, fmt.Sprintf("Failed to read object: %v", err), http.StatusInternalServerError)
		return
	}
}

// handlePut uploads an object to the bucket
func (ph *ProxyHandler) handlePut(w http.ResponseWriter, r *http.Request, objectPath string) {
	ctx := r.Context()

	if err := ph.bucket.Upload(ctx, objectPath, r.Body); err != nil {
		http.Error(w, fmt.Sprintf("Failed to upload object: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Object %s uploaded successfully\n", objectPath)
}

// handleDelete deletes an object from the bucket
func (ph *ProxyHandler) handleDelete(w http.ResponseWriter, r *http.Request, objectPath string) {
	ctx := r.Context()

	if err := ph.bucket.Delete(ctx, objectPath); err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete object: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleHead checks if an object exists
func (ph *ProxyHandler) handleHead(w http.ResponseWriter, r *http.Request, objectPath string) {
	ctx := r.Context()

	exists, err := ph.bucket.Exists(ctx, objectPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to check object: %v", err), http.StatusInternalServerError)
		return
	}

	if !exists {
		http.Error(w, "Object not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}
