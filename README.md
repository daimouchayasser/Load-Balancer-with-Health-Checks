# Load Balancer with Health Checks

A round-robin load balancer implemented in Go that proxies HTTP requests to backend servers and performs automatic health checks.

## Features

- **Round-robin load balancing**: Distributes requests evenly across healthy backend servers
- **Health checks**: Automatically pings `/health` endpoint every 10 seconds
- **Concurrent health checking**: Uses goroutines and channels for efficient health monitoring
- **Automatic failover**: Removes unhealthy backends from the pool
- **Thread-safe**: Uses proper synchronization for concurrent access

## Architecture

- **LoadBalancer**: Main load balancer that manages backend servers and implements round-robin
- **BackendServer**: Represents a backend server with health status
- **TestServer**: Simple HTTP server for testing with `/health` endpoint

## Usage

### 1. Start the Load Balancer

```bash
go run main.go
```

The load balancer will start on port `:8080` and expect backend servers on ports `:8081`, `:8082`, and `:8083`.

### 2. Start Test Servers

In separate terminals, start the test servers:

```bash
# Start all test servers
go run run_test_servers.go all

# Or start individual servers
go run run_test_servers.go 8081
go run run_test_servers.go 8082
go run run_test_servers.go 8083
```

### 3. Test the Load Balancer

Send requests to the load balancer:

```bash
# Test load balancing
curl http://localhost:8080/

# Test health endpoint
curl http://localhost:8080/health
```

### 4. Test Health Checks

1. Start the load balancer and test servers
2. Kill one of the test servers (Ctrl+C)
3. Watch the logs - the load balancer should detect the unhealthy server
4. Continue sending requests - they should only go to healthy servers

## Testing Scenarios

### Scenario 1: Normal Operation
1. Start load balancer: `go run main.go`
2. Start all test servers: `go run run_test_servers.go all`
3. Send requests: `curl http://localhost:8080/`
4. Observe round-robin distribution in logs

### Scenario 2: Server Failure
1. Start load balancer and test servers
2. Kill one test server (Ctrl+C in its terminal)
3. Wait 10 seconds for health check
4. Send requests - only healthy servers should respond

### Scenario 3: Server Recovery
1. After killing a server, restart it
2. Wait for health check to detect recovery
3. Verify server is back in rotation

## Configuration

The load balancer can be configured by modifying the `main.go` file:

- **Health check interval**: Currently 10 seconds (modify `ticker` in `StartHealthChecker`)
- **Backend servers**: Add/remove servers in the `main()` function
- **Load balancer port**: Change `:8080` in the `http.Server` configuration
- **Health check timeout**: Modify `Timeout` in the `http.Client`

## Logs

The load balancer provides detailed logging:
- Backend addition/removal
- Health check results
- Request proxying
- Error conditions

## Dependencies

- Go 1.21+
- Standard library only (no external dependencies for core functionality)
- `github.com/gorilla/mux` (for potential future enhancements)

## Implementation Details

### Health Checking
- Performed every 10 seconds using a ticker
- Each health check runs in its own goroutine
- Uses HTTP GET to `/health` endpoint
- 5-second timeout per health check
- Thread-safe health status updates

### Load Balancing
- Round-robin algorithm with health awareness
- Skips unhealthy servers automatically
- Thread-safe backend selection
- Graceful handling of no healthy backends

### Concurrency
- Health checks run concurrently using goroutines
- Proper synchronization with mutexes
- Non-blocking health check operations
- Channel-based communication for health status updates
