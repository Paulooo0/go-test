# Testing Guide

## Quick Test Summary

✅ **12/12 Unit Tests Passing (100%)**

### Running Tests

```bash
# Run all tests
go test -v ./...

# Run handler tests
go test -v ./internal/handler

# Run service tests
go test -v ./internal/service/reportservice

# Run with coverage
go test -cover ./...
```

## Endpoint Testing

### Prerequisites
1. Start Node.js backend: `cd ../backend && npm start`
2. Ensure database is seeded
3. Start Go service: `make run` or `go run ./cmd/server`

### Testing Endpoints

```bash
# Health check
curl http://localhost:8080/health

# Generate PDF report
curl http://localhost:8080/api/v1/students/1/report -o report.pdf

# Test with headers
curl -i http://localhost:8080/api/v1/students/1/report

# Invalid student ID
curl http://localhost:8080/api/v1/students/invalid/report

# Non-existent student
curl http://localhost:8080/api/v1/students/99999/report
```

## Test Coverage

- **Handler (8 tests)**
  - Successful PDF generation
  - Invalid input validation
  - Error handling (404, 500)
  - JSON parsing and response formatting

- **Service (4 tests)**
  - PDF generation
  - Special character support
  - Edge case handling
  - Utility functions

## Test Commands

See [Makefile](./Makefile) for available commands:

```bash
make build    # Build binary
make run      # Build and run service
make test     # Run tests
make clean    # Clean build artifacts
make fmt      # Format code
make lint     # Run linter (if installed)
```
