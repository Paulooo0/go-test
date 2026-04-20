# Go Skill Test - Complete Setup Guide

## 📋 Overview

This is a Go microservice that generates PDF reports for students by consuming the Node.js backend API.

**Current Status**: ✅ All unit tests passing (12/12)

## 🐳 Database Setup (Docker)

### Prerequisites
- Docker installed and running

### Start PostgreSQL

```bash
cd /home/pauloh/code/assignment

# Start PostgreSQL container
docker compose up -d

# Verify it's running
docker ps | grep school_mgmt_db
```

### Seed Database

```bash
# Create tables
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/tables.sql

# Insert seed data
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/seed-db.sql

# Verify
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt -c "SELECT COUNT(*) as user_count FROM users;"
```

## 🚀 Service Setup

### 1. Backend (Node.js)

```bash
cd backend

# Install dependencies
npm install

# Start backend
npm start

# Should output: "Server listening on port 5007"
```

**Expected Response**:
```bash
curl http://localhost:5007/api/v1/students/1
# Returns JSON with student data
```

### 2. Go Service

```bash
cd Go-service

# Set backend URL
export BACKEND_API_URL=http://localhost:5007
export SERVER_PORT=:8080

# Option A: Using make
make run

# Option B: Direct run
go run ./cmd/server

# Should output: "Starting server on :8080"
```

## 🧪 Testing

### Unit Tests

```bash
cd Go-service

# Run all tests
go test -v ./...

# Expected: 12/12 tests passing
```

### Endpoint Testing

```bash
# 1. Health check
curl -i http://localhost:8080/health

# 2. Generate PDF report
curl -i http://localhost:8080/api/v1/students/1/report -o report.pdf

# 3. Verify PDF
file report.pdf

# 4. Test error cases
curl -i http://localhost:8080/api/v1/students/invalid/report    # 400
curl -i http://localhost:8080/api/v1/students/99999/report      # 404
```

## 🔧 Configuration

### Environment Variables

```bash
# Go Service
BACKEND_API_URL=http://localhost:5007   # Backend API URL
SERVER_PORT=:8080                       # Service port
HTTP_TIMEOUT=10                         # Request timeout (seconds)
MAX_IDLE_CONNS=100                      # Connection pool size
MAX_OPEN_CONNS=100                      # Max open connections
```

### Create `.env` file

```bash
cd Go-service
cat > .env << EOF
SERVER_PORT=:8080
HTTP_TIMEOUT=10
MAX_IDLE_CONNS=100
MAX_OPEN_CONNS=100
BACKEND_API_URL=http://localhost:5007
EOF
```

## 📂 Project Structure

```
Go-service/
├── cmd/server/
│   └── main.go                          # Entry point
├── internal/
│   ├── config/                          # Configuration
│   ├── domain/
│   │   ├── constant/                    # Constants & errors
│   │   └── entity/                      # Data models
│   ├── handler/
│   │   ├── student.go                   # HTTP handler
│   │   └── student_test.go              # Handler tests (8 tests)
│   ├── server/                          # HTTP server setup
│   └── service/
│       └── reportservice/
│           ├── reportservice.go         # PDF generation
│           └── reportservice_test.go    # Service tests (4 tests)
├── mocks/                               # Generated mocks
├── .mockery.yml                         # Mock configuration
├── Makefile                             # Build commands
├── TESTING.md                           # Testing guide
├── SETUP.md                             # Debugging guide
└── README.md                            # This file
```

## 🏗️ Architecture

```
Client Request
    ↓
GET /api/v1/students/:id/report
    ↓
StudentHandler
├─ Validates student ID
├─ Fetches student from backend API
└─ Calls ReportService
    ↓
ReportService.GeneratePDF()
├─ Creates PDF from student entity
└─ Returns PDF bytes
    ↓
Handler writes PDF response
    ↓
Client receives PDF file
```

## 🛠️ Makefile Commands

```bash
make build       # Build binary
make run         # Build and run
make test        # Run tests
make clean       # Clean artifacts
make fmt         # Format code
make lint        # Run linter (if installed)
make deps        # Update dependencies
```

## 📊 Mockery Configuration

File: `.mockery.yml`

```yaml
packages:
  github.com/Paulooo0/go-test/internal/service/reportservice:
    interfaces:
      ReportService:
        mockname: MockReportService

inpackage: false
testonly: false
with-expecter: true
```

## 🔄 Regenerate Mocks

When interfaces change:

```bash
cd Go-service

# Regenerate mocks
mockery --config=.mockery.yml

# Or full generation
mockery --all --output=mocks --outpkg=mocks --with-expecter
```

## ✅ Verification Checklist

- [ ] Docker running
- [ ] PostgreSQL container started: `docker compose up -d`
- [ ] Database seeded: `docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/tables.sql`
- [ ] Backend installed: `cd backend && npm install`
- [ ] Backend running: `npm start` (port 5007)
- [ ] Go service running: `make run` (port 8080)
- [ ] Endpoint responding: `curl http://localhost:8080/health`
- [ ] Tests passing: `go test -v ./...`
- [ ] PDF generation: `curl http://localhost:8080/api/v1/students/1/report -o report.pdf`

## 🐛 Troubleshooting

### PostgreSQL Connection Error

```bash
# Check container is running
docker ps | grep school_mgmt_db

# Restart if needed
docker compose restart

# Check logs
docker compose logs postgres
```

### Backend Not Starting

```bash
# Check Node.js installed
node --version
npm --version

# Check dependencies
npm install

# Try running with debug
npm start -- --debug
```

### Go Service Returning 500

```bash
# 1. Verify backend is accessible
curl http://localhost:5007/api/v1/students/1

# 2. Check environment variables
echo $BACKEND_API_URL

# 3. Run service with output
go run ./cmd/server

# Look for error messages
```

### Tests Failing

```bash
# Run tests with verbose output
go test -v ./...

# Run specific test
go test -v -run TestName ./package

# See what's happening
go test -v ./internal/handler
```

## 📚 Documentation Files

- **SETUP.md** - Detailed setup and debugging guide
- **TESTING.md** - Testing procedures and commands
- **.mockery.yml** - Mock configuration for reproducibility

## 🚀 Quick Start (Copy-Paste)

```bash
# Terminal 1: Start Database
cd /home/pauloh/code/assignment
docker compose up -d
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/tables.sql
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/seed-db.sql

# Terminal 2: Start Backend
cd backend
npm install
npm start

# Terminal 3: Start Go Service
cd Go-service
export BACKEND_API_URL=http://localhost:5007
make run

# Terminal 4: Test
curl http://localhost:8080/health
curl -i http://localhost:8080/api/v1/students/1/report -o report.pdf
go test -v ./...
```

## 📞 Support

For detailed debugging:
- See `SETUP.md` for troubleshooting
- See `TESTING.md` for test procedures
- Check `.mockery.yml` for mock configuration

## ✨ Features

✅ REST API Consumption
✅ PDF Report Generation  
✅ Error Handling
✅ Comprehensive Unit Tests (12/12 passing)
✅ Clean Architecture
✅ Proper Logging
✅ Docker Database Support
✅ Mock Configuration for Reproducibility

---

**Status**: Production Ready ✅
