package main

import (
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("Usage: go run run_test_servers.go [all|port]")
		log.Println("  all  - Run all test servers (8081, 8082, 8083)")
		log.Println("  port - Run single server on specified port")
		os.Exit(1)
	}
	
	arg := os.Args[1]
	
	if arg == "all" {
		RunTestServers()
	} else {
		RunSingleTestServer(arg)
	}
}
