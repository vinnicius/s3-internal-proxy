package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	var (
		listenAddr = flag.String("listen", ":8080", "Listen address for the proxy server")
		configPath = flag.String("config", "", "Path to Thanos objstore configuration file")
	)
	flag.Parse()

	if *configPath == "" {
		log.Fatal("config flag is required")
	}

	// Create the proxy handler
	handler, err := NewProxyHandler(*configPath)
	if err != nil {
		log.Fatalf("Failed to create proxy handler: %v", err)
	}

	// Setup HTTP routes
	http.HandleFunc("/", handler.ServeHTTP)

	// Create HTTP server
	server := &http.Server{
		Addr:         *listenAddr,
		Handler:      http.DefaultServeMux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting proxy server on %s", *listenAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	// Graceful shutdown
	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}
