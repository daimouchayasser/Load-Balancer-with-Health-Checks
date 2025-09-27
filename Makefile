.PHONY: help build run-lb run-servers test clean

help:
	@echo "Load Balancer with Health Checks"
	@echo "================================"
	@echo ""
	@echo "Available commands:"
	@echo "  build        - Build all Go binaries"
	@echo "  run-lb       - Run the load balancer"
	@echo "  run-servers  - Run all test servers"
	@echo "  test         - Run load balancer tests"
	@echo "  clean        - Clean build artifacts"
	@echo ""
	@echo "Quick start:"
	@echo "  1. make run-servers  (in one terminal)"
	@echo "  2. make run-lb       (in another terminal)"
	@echo "  3. make test         (in a third terminal)"

build:
	@echo "Building load balancer..."
	go build -o load-balancer main.go
	@echo "Building test servers..."
	go build -o test-servers run_test_servers.go test_servers.go
	@echo "Building test client..."
	go build -o test-client test_load_balancer.go
	@echo "Build complete!"

run-lb:
	@echo "Starting load balancer on :8080..."
	go run main.go

run-servers:
	@echo "Starting test servers on :8081, :8082, :8083..."
	go run run_test_servers.go all

test:
	@echo "Running load balancer tests..."
	go run test_load_balancer.go

clean:
	@echo "Cleaning build artifacts..."
	rm -f load-balancer test-servers test-client
	@echo "Clean complete!"

# Individual server commands
run-server-8081:
	go run run_test_servers.go 8081

run-server-8082:
	go run run_test_servers.go 8082

run-server-8083:
	go run run_test_servers.go 8083
