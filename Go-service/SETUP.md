# Go Service Setup & Testing Guide

## 🚀 Quick Setup (Docker Database)

### Step 1: Start PostgreSQL with Docker

```bash
# From project root
docker compose up -d

# Verify it's running
docker ps | grep school_mgmt_db
```

### Step 2: Seed the Database

```bash
# Create tables
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/tables.sql

# Seed data
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/seed-db.sql
```

### Step 3: Verify Database Setup

```bash
# Check users exist
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt -c "SELECT COUNT(*) FROM users;"

# Check database is ready
docker exec school_mgmt_db pg_isready -U postgres
```

## 🔧 Start Services

### Terminal 1: Start Node.js Backend

```bash
cd backend
npm install  # if not already done
npm start

# Should output: "Server listening on port 5007"
```

### Terminal 2: Start Go Service

```bash
cd Go-service
export BACKEND_API_URL=http://localhost:5007
make run

# Should output: "Starting server on :8080"
```

### Terminal 3: Test the Endpoint

```bash
# Health check
curl http://localhost:8080/health

# Get student report
curl -i http://localhost:8080/api/v1/students/1/report -o report.pdf

# Verify PDF was generated
file report.pdf
```

## 🐛 Debugging 500 Error

If you get `500 Internal Server Error`, check these things:

### 1. Verify Backend is Responding

```bash
# Check backend health
curl -i http://localhost:5007/health

# Try to fetch a student directly
curl -i http://localhost:5007/api/v1/students/1

# Expected: 200 OK with student JSON
```

### 2. Check Database has Students

```bash
# Connect to database
docker exec -it school_mgmt_db psql -U postgres -d school_mgmt

# Check users exist
SELECT id, name, email, role_id FROM users LIMIT 5;

# Check if role_id 3 (Student) exists
SELECT id, name FROM roles;
```

### 3. Check Backend API Endpoint

The backend endpoint `/api/v1/students/:id` expects to return JSON like:

```json
{
  "id": 1,
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com",
  "phone": "1234567890",
  "roll_no": "A001",
  "class": "10",
  "section": "A",
  "dob": "2008-01-15",
  "gender": "Male",
  "address": "123 Main St",
  "created_at": "2024-01-01"
}
```

### 4. Check Go Service Logs

```bash
# Run Go service with debug output
cd Go-service
export BACKEND_API_URL=http://localhost:5007
go run ./cmd/server
```

Watch for error messages that show what went wrong.

## 🧪 Run Tests

```bash
cd Go-service

# Run all tests
go test -v ./...

# Run specific test
go test -v -run TestGetStudentReport_Success ./internal/handler

# Run with coverage
go test -cover ./...
```

## 🔄 Regenerate Mocks

After modifying interfaces, regenerate mocks:

```bash
cd Go-service

# Using mockery config
mockery --all --output=mocks --outpkg=mocks --with-expecter

# Or use the config file
mockery --config=.mockery.yml
```

## 📊 Database Info

- **Host**: localhost
- **Port**: 5432
- **User**: postgres
- **Password**: postgres
- **Database**: school_mgmt

### Connect Directly

```bash
# From command line
docker exec -it school_mgmt_db psql -U postgres -d school_mgmt

# Useful queries
\dt                              # List all tables
\d users                         # Show users table structure
SELECT * FROM users;             # Show all users
SELECT * FROM roles;             # Show all roles
```

## 🛑 Stop Services

```bash
# Stop Go service
# Ctrl+C in Terminal 2

# Stop backend
# Ctrl+C in Terminal 1

# Stop Docker database
docker compose down

# Remove all volumes
docker compose down -v
```

## ✅ Verification Checklist

- [ ] Docker PostgreSQL running
- [ ] Database seeded with data
- [ ] Backend running on :5007
- [ ] Go service running on :8080
- [ ] `curl http://localhost:5007/api/v1/students/1` returns 200
- [ ] `curl http://localhost:8080/api/v1/students/1/report` returns PDF
- [ ] Tests pass: `go test -v ./...`

## 📝 Common Commands

```bash
# Check service health
curl http://localhost:8080/health

# Generate report PDF
curl http://localhost:8080/api/v1/students/1/report -o report.pdf

# Test with headers
curl -i http://localhost:8080/api/v1/students/1/report

# Test invalid ID
curl http://localhost:8080/api/v1/students/invalid/report

# View Docker logs
docker compose logs -f

# Run tests
go test -v ./...

# Clean build
make clean && make build
```

## 🆘 Troubleshooting

### PostgreSQL won't start

```bash
# Check Docker is running
docker info

# Check compose file
cat docker-compose.yml

# Try starting fresh
docker compose down -v
docker compose up -d
```

### Backend returns 500

```bash
# Check backend logs
# Look for database connection error

# Verify database URL in backend/.env
cat backend/.env | grep DATABASE_URL
```

### Go service returns 500

```bash
# Check backend URL is correct
echo $BACKEND_API_URL

# Test backend directly
curl http://localhost:5007/api/v1/students/1

# Check logs from go service startup
```

### Tests fail

```bash
# Run tests with verbose output
go test -v ./...

# Run specific test
go test -v -run TestName ./package
```
