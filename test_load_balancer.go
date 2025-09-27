package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// TestLoadBalancer sends test requests to the load balancer
func TestLoadBalancer() {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	loadBalancerURL := "http://localhost:8080"
	
	fmt.Println("Testing Load Balancer")
	fmt.Println("====================")
	
	// Test 1: Send multiple requests to see round-robin
	fmt.Println("\n1. Testing round-robin distribution:")
	for i := 0; i < 6; i++ {
		resp, err := client.Get(loadBalancerURL + "/")
		if err != nil {
			log.Printf("Request %d failed: %v", i+1, err)
			continue
		}
		
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		
		if err != nil {
			log.Printf("Failed to read response %d: %v", i+1, err)
			continue
		}
		
		fmt.Printf("Request %d: %s\n", i+1, string(body))
		time.Sleep(1 * time.Second)
	}
	
	// Test 2: Test health endpoint
	fmt.Println("\n2. Testing health endpoint:")
	resp, err := client.Get(loadBalancerURL + "/health")
	if err != nil {
		log.Printf("Health check failed: %v", err)
	} else {
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		
		if err != nil {
			log.Printf("Failed to read health response: %v", err)
		} else {
			fmt.Printf("Health response: %s\n", string(body))
		}
	}
	
	// Test 3: Continuous requests (useful for testing during server failures)
	fmt.Println("\n3. Starting continuous requests (press Ctrl+C to stop):")
	fmt.Println("   This is useful for testing server failure scenarios")
	
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	
	requestCount := 0
	for range ticker.C {
		requestCount++
		resp, err := client.Get(loadBalancerURL + "/")
		if err != nil {
			fmt.Printf("Request %d: ERROR - %v\n", requestCount, err)
		} else {
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			
			if err != nil {
				fmt.Printf("Request %d: ERROR reading response - %v\n", requestCount, err)
			} else {
				fmt.Printf("Request %d: %s\n", requestCount, string(body))
			}
		}
	}
}

func main() {
	TestLoadBalancer()
}
