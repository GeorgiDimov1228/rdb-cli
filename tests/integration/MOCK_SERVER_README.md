# Mock API Server for Integration Testing

## Purpose

The `mock_server.go` file provides a lightweight HTTP server that mimics the Radibase API for testing purposes. While currently not actively used (tests run against the real API), it's preserved for future scenarios where isolated testing is needed.

## When to Use the Mock Server

### Ideal For:
- **CI/CD Pipelines**: GitHub Actions or other CI systems where real API credentials shouldn't be exposed
- **Offline Development**: Testing when you don't have internet access or VPN connection
- **Destructive Testing**: Safely test delete/create operations without affecting real data
- **Rate Limit Avoidance**: Run extensive tests without hitting API rate limits
- **Edge Case Testing**: Simulate specific error conditions or responses that are hard to reproduce with real API
- **Performance Testing**: Load test the CLI without impacting production API

### Current Status:
- **Source**: `mock_server.go` exists but is not compiled by default
- **Integration**: Test scripts have `--with-mock` flag support
- **Default**: Tests currently use real API (more reliable for actual integration testing)

## How to Enable Mock Server

### 1. Build the Mock Server
```bash
cd tests/integration
go build -o mock_server mock_server.go
```

### 2. Run Tests with Mock Server
```bash
# Use the mock server for all tests
./integration_test.sh --with-mock

# Or set environment variable
export TEST_API_URL="http://localhost:8080"
./integration_test.sh
```

### 3. Run Mock Server Standalone
```bash
# Start mock server on default port (8080)
./mock_server

# Start on custom port
./mock_server -port 9090

# Start with initial seed data
./mock_server -seed
```

## Mock Server Features

### Endpoints Supported:
- `/api/*` - General API endpoints
- `/host/*` - Host resources (VMs, VPCs, etc.)
- `/common/*` - Common resources (users, roles, etc.)
- `/sell/*` - Billing resources
- `/health` - Health check endpoint

### Authentication:
- Requires `Authorization: Bearer <token>` header
- Any non-empty token is accepted in mock mode

### Data Persistence:
- In-memory storage (resets on restart)
- Seed data option for consistent testing
- Thread-safe for concurrent requests

### Responses:
- Returns proper JSON structure matching real API
- Simulates successful CRUD operations
- Generates IDs for created resources

## Mock Server Limitations

1. **No Complex Logic**: Doesn't implement business rules or validations
2. **No Real Persistence**: Data is lost when server stops
3. **Limited Actions**: Custom actions (like `delete_vm`) return success without real processing
4. **No State Relationships**: Doesn't enforce referential integrity
5. **Basic Error Simulation**: Only basic error cases are simulated

## Example Test Scenarios

### Scenario 1: Test Without Real API Access
```bash
# Build and start mock server
go build -o mock_server mock_server.go
./mock_server &
MOCK_PID=$!

# Run tests
export RDB_API_BASE_URL="http://localhost:8080"
export RDB_API_BEARER_TOKEN="test-token"
./rdb vpc list
./rdb iac validate test.yaml

# Cleanup
kill $MOCK_PID
```

### Scenario 2: CI/CD Pipeline
```yaml
# .github/workflows/test.yml
- name: Build Mock Server
  run: |
    cd tests/integration
    go build -o mock_server mock_server.go
    ./mock_server &

- name: Run Integration Tests
  env:
    TEST_API_URL: http://localhost:8080
    TEST_API_TOKEN: ci-test-token
  run: make test-iac
```

### Scenario 3: Load Testing
```bash
# Start mock server
./mock_server &

# Run parallel requests
for i in {1..100}; do
  ./rdb vpc list &
done
wait
```

## Future Enhancements

If mock server becomes actively used, consider:

1. **Response Templates**: Load responses from JSON files
2. **Scenario Scripts**: Define sequences of responses for complex workflows
3. **Error Injection**: Controllable error responses for resilience testing
4. **Metrics**: Track requests for performance analysis
5. **State Persistence**: Optional file-based storage for longer tests
6. **WebSocket Support**: For real-time features
7. **GraphQL Endpoint**: If API adds GraphQL support

## Decision: Keep for Future Use

The mock server is intentionally preserved because:
- Zero maintenance cost (just a single Go file)
- Valuable for CI/CD when that gets implemented
- Useful for contributors without API access
- Good foundation for offline development
- Enables safe destructive testing

For now, production testing against the real API is preferred as it provides higher confidence that the CLI actually works with the real infrastructure.