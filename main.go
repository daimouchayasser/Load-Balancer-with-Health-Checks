package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

// BackendServer represents a backend server in the load balancer pool
type BackendServer struct {
	URL    string
	Health bool
	mu     sync.RWMutex
}

// SetHealth sets the health status of the backend server
func (b *BackendServer) SetHealth(healthy bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Health = healthy
}

// IsHealthy returns the health status of the backend server
func (b *BackendServer) IsHealthy() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.Health
}

// LoadBalancer manages the backend servers and implements round-robin load balancing
type LoadBalancer struct {
	backends []*BackendServer
	current  int
	mu       sync.RWMutex
	healthCh chan *BackendServer
}

// NewLoadBalancer creates a new load balancer instance
func NewLoadBalancer() *LoadBalancer {
	return &LoadBalancer{
		backends: make([]*BackendServer, 0),
		current:  0,
		healthCh: make(chan *BackendServer, 100),
	}
}

// AddBackend adds a new backend server to the pool
func (lb *LoadBalancer) AddBackend(backendURL string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	
	backend := &BackendServer{
		URL:    backendURL,
		Health: true, // Assume healthy initially
	}
	lb.backends = append(lb.backends, backend)
	log.Printf("Added backend: %s", backendURL)
}

// RemoveBackend removes a backend server from the pool
func (lb *LoadBalancer) RemoveBackend(backendURL string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	
	for i, backend := range lb.backends {
		if backend.URL == backendURL {
			lb.backends = append(lb.backends[:i], lb.backends[i+1:]...)
			log.Printf("Removed backend: %s", backendURL)
			return
		}
	}
}

// GetNextBackend returns the next healthy backend server using round-robin
func (lb *LoadBalancer) GetNextBackend() *BackendServer {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	
	if len(lb.backends) == 0 {
		return nil
	}
	
	// Find next healthy backend
	attempts := 0
	for attempts < len(lb.backends) {
		backend := lb.backends[lb.current]
		lb.current = (lb.current + 1) % len(lb.backends)
		
		if backend.IsHealthy() {
			return backend
		}
		attempts++
	}
	
	return nil // No healthy backends available
}

// HealthCheck performs a health check on a backend server
func (lb *LoadBalancer) HealthCheck(backend *BackendServer) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	
	healthURL := backend.URL + "/health"
	resp, err := client.Get(healthURL)
	
	healthy := false
	if err == nil {
		resp.Body.Close()
		healthy = resp.StatusCode == http.StatusOK
	}
	
	backend.SetHealth(healthy)
	
	if healthy {
		log.Printf("Backend %s is healthy", backend.URL)
	} else {
		log.Printf("Backend %s is unhealthy: %v", backend.URL, err)
	}
}

// StartHealthChecker starts the health checking routine
func (lb *LoadBalancer) StartHealthChecker(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	// Initial health check
	lb.mu.RLock()
	backends := make([]*BackendServer, len(lb.backends))
	copy(backends, lb.backends)
	lb.mu.RUnlock()
	
	for _, backend := range backends {
		go lb.HealthCheck(backend)
	}
	
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			lb.mu.RLock()
			backends := make([]*BackendServer, len(lb.backends))
			copy(backends, lb.backends)
			lb.mu.RUnlock()
			
			for _, backend := range backends {
				go lb.HealthCheck(backend)
			}
		}
	}
}

// ServeHTTP implements the http.Handler interface for the load balancer
func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	backend := lb.GetNextBackend()
	if backend == nil {
		http.Error(w, "No healthy backends available", http.StatusServiceUnavailable)
		return
	}
	
	// Create reverse proxy
	target, err := url.Parse(backend.URL)
	if err != nil {
		http.Error(w, "Invalid backend URL", http.StatusInternalServerError)
		return
	}
	
	proxy := httputil.NewSingleHostReverseProxy(target)
	
	// Update the request to be handled by the backend
	r.URL.Host = target.Host
	r.URL.Scheme = target.Scheme
	r.Header.Set("X-Forwarded-For", r.RemoteAddr)
	
	log.Printf("Proxying request to %s", backend.URL)
	proxy.ServeHTTP(w, r)
}

func main() {
	// Create load balancer
	lb := NewLoadBalancer()
	
	// Add backend servers (these will be our test servers)
	lb.AddBackend("http://localhost:8081")
	lb.AddBackend("http://localhost:8082")
	lb.AddBackend("http://localhost:8083")
	
	// Start health checker
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go lb.StartHealthChecker(ctx)
	
	// Start load balancer server
	server := &http.Server{
		Addr:    ":8080",
		Handler: lb,
	}
	
	log.Println("Load balancer starting on :8080")
	log.Println("Backend servers should be running on :8081, :8082, :8083")
	log.Println("Health checks will run every 10 seconds")
	
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Load balancer failed to start:", err)
	}
}
