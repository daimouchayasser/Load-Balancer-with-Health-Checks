package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// TestServer represents a simple HTTP server for testing
type TestServer struct {
	Port     string
	Server   *http.Server
	Healthy  bool
	shutdown chan bool
}

// NewTestServer creates a new test server
func NewTestServer(port string) *TestServer {
	ts := &TestServer{
		Port:     port,
		Healthy:  true,
		shutdown: make(chan bool),
	}
	
	mux := http.NewServeMux()
	mux.HandleFunc("/", ts.handleRoot)
	mux.HandleFunc("/health", ts.handleHealth)
	
	ts.Server = &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	
	return ts
}

// handleRoot handles the root path
func (ts *TestServer) handleRoot(w http.ResponseWriter, r *http.Request) {
	response := fmt.Sprintf("Hello from server on port %s! Time: %s", 
		ts.Port, time.Now().Format(time.RFC3339))
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, response)
	log.Printf("Server %s handled request from %s", ts.Port, r.RemoteAddr)
}

// handleHealth handles the health check endpoint
func (ts *TestServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if ts.Healthy {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK - Server %s is healthy", ts.Port)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(w, "UNHEALTHY - Server %s is not healthy", ts.Port)
	}
}

// SetHealth sets the health status of the server
func (ts *TestServer) SetHealth(healthy bool) {
	ts.Healthy = healthy
	log.Printf("Server %s health status changed to: %v", ts.Port, healthy)
}

// Start starts the test server
func (ts *TestServer) Start() {
	go func() {
		log.Printf("Starting test server on port %s", ts.Port)
		if err := ts.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server %s error: %v", ts.Port, err)
		}
	}()
}

// Stop stops the test server
func (ts *TestServer) Stop() {
	log.Printf("Stopping server on port %s", ts.Port)
	ts.Server.Close()
	ts.shutdown <- true
}

// WaitForShutdown waits for the server to be shut down
func (ts *TestServer) WaitForShutdown() {
	<-ts.shutdown
}

// RunTestServers starts multiple test servers for load balancer testing
func RunTestServers() {
	// Create test servers
	servers := []*TestServer{
		NewTestServer("8081"),
		NewTestServer("8082"),
		NewTestServer("8083"),
	}
	
	// Start all servers
	for _, server := range servers {
		server.Start()
	}
	
	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	// Wait for shutdown signal
	<-sigChan
	log.Println("Shutting down test servers...")
	
	// Stop all servers
	for _, server := range servers {
		server.Stop()
	}
	
	// Wait for all servers to stop
	for _, server := range servers {
		server.WaitForShutdown()
	}
	
	log.Println("All test servers stopped")
}

// RunSingleTestServer starts a single test server (for individual testing)
func RunSingleTestServer(port string) {
	server := NewTestServer(port)
	server.Start()
	
	// Set up signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	<-sigChan
	log.Printf("Shutting down server on port %s...", port)
	server.Stop()
	server.WaitForShutdown()
}
