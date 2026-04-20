# Go Skill Test Roadmap

## 🎯 Objective
Build a standalone **Go microservice** that generates PDF reports for students by consuming the existing Node.js backend API at `/api/v1/students/:id`, demonstrating REST API consumption, JSON parsing, and microservice integration.

---

## 📋 Phase 1: Project Setup & Architecture

### Goals
- Establish Go service structure following best practices
- Set up development environment
- Configure module dependencies

### Tasks
1. **Initialize Go Module**
   - Run `go mod init github.com/pauloh/assignment/Go-service`
   - Create `go.mod` and `go.sum` files

2. **Project Structure**
   - Create directories following the provided rules:
     ```
     Go-service/
     ├── cmd/server/           # Entry point
     │   └── main.go
     ├── internal/
     │   ├── config/           # Environment variables
     │   ├── domain/
     │   │   ├── constant/     # Constants
     │   │   └── entity/       # Domain models
     │   ├── infra/            # External services
     │   ├── repo/             # Data repositories
     │   ├── server/
     │   │   ├── handler/      # HTTP handlers
     │   │   ├── model/        # HTTP models (for parsing)
     │   │   ├── route/        # Route definitions
     │   │   └── server.go     # Server initialization
     │   └── service/      # Business logic
     ├── go.mod
     ├── go.sum
     ├── Makefile              # Build commands
     └── .env.example          # Environment template
     ```

3. **Install Dependencies**
   - `go get github.com/gin-gonic/gin` - HTTP framework
   - `go get github.com/joho/godotenv` - Environment variables
   - `go get github.com/pdfme/pdf` or `github.com/jung-kurt/gofpdf` - PDF generation
   - `go get github.com/go-playground/validator/v10` - Validation (optional)

---

## 📍 Phase 2: Configuration & Infrastructure

### Goals
- Set up environment configuration
- Create HTTP client for consuming Node.js API

### Tasks
1. **Environment Configuration** (`internal/config/config.go`)
   - Read from `.env.example` file
   - Configuration struct for:
     - Backend API URL (e.g., `http://localhost:5007`)
     - Go service port (e.g., `:8080`)
     - HTTP timeouts

2. **HTTP Client Setup** (`internal/infra/api_client.go`)
   - Create HTTP client with timeout and retry logic
   - Implement method to call `GET /api/v1/students/:id` from Node.js backend
   - Handle authentication (JWT tokens if required)
   - Error handling for network failures

3. **Error Handling**
   - Define custom error types in `internal/domain/constant/errors.go`
   - Log errors consistently

---

## 🏗️ Phase 3: Domain & Entity Layer

### Goals
- Define data models representing student and report data

### Tasks
1. **Student Entity** (`internal/domain/entity/student.go`)
   - Map Node.js API response to Go struct
   - Parse JSON from `/api/v1/students/:id`

2. **Report Entity** (`internal/domain/entity/report.go`)
   - PDF report representation
   - Metadata (generated date, filename, etc.)

3. **Constants** (`internal/domain/constant/`)
   - API endpoints
   - Error messages
   - PDF constants (page size, fonts, margins)

---

## 🔄 Phase 4: Service Layer

### Goals
- Implement business logic for report generation
- Follow single responsibility principle

### Tasks
1. **Student Service** (`internal/server/service/studentservice/student.go`)
   - Interface: `StudentService`
   - Method: `FetchStudentByID(id string) (*entity.Student, error)`
   - Uses: HTTP client to call Node.js API
   - Returns: Student entity or error

2. **Report Service** (`internal/server/service/reportservice/report.go`)
   - Interface: `ReportService`
   - Method: `GeneratePDFReport(student *entity.Student) ([]byte, error)`
   - Responsibility: Create PDF content from student data
   - Returns: PDF bytes or error

3. **Orchestration Service** (`internal/server/service/reportservice/report.go` or separate file)
   - Coordinate fetching student data + generating PDF
   - Handle overall workflow errors

---

## 🌐 Phase 5: HTTP Layer (Handlers & Models)

### Goals
- Create REST endpoint `/api/v1/students/:id/report`
- Parse requests and return responses

### Tasks
1. **HTTP Models** (`internal/server/model/`)
   - Request models for parsing query/path params
   - Response models for success/error responses

2. **Student Handler** (`internal/server/handler/student_handler.go`)
   - Endpoint: `GET /api/v1/students/:id/report`
   - Extract student ID from URL path
   - Call report service
   - Return PDF file with proper headers:
     - `Content-Type: application/pdf`
     - `Content-Disposition: attachment; filename="student_report_<id>.pdf"`

3. **Error Handler Middleware**
   - Standardized error responses
   - Logging of errors

---

## 🛣️ Phase 6: Routing & Server

### Goals
- Set up HTTP server and routes
- Initialize all dependencies

### Tasks
1. **Route Setup** (`internal/server/route/route.go`)
   - Register handlers
   - Define routes with proper HTTP methods
   - Optional: Add middleware (logging, CORS, auth)

2. **Server Initialization** (`internal/server/server.go`)
   - Dependency injection for services
   - Server lifecycle management

3. **Main Entry Point** (`cmd/server/main.go`)
   - Load configuration
   - Initialize server
   - Start listening on configured port

---

## 🧪 Phase 7: Testing & Validation

### Goals
- Ensure correctness of implementation
- Manual and automated testing

### Tasks
1. **Unit Tests**
   - Test service layer methods
   - Mock HTTP client for student API
   - Test PDF generation

2. **Integration Tests**
   - Test full flow: fetch student → generate PDF
   - Use test server

3. **Manual Testing**
   - Ensure Node.js backend is running on `:5007`
   - Ensure PostgreSQL database is seeded
   - Test endpoint: `curl http://localhost:8080/api/v1/students/1/report -o report.pdf`
   - Verify PDF content correctness

4. **Load Testing** (Optional)
   - Test with multiple concurrent requests
   - Monitor resource usage

---

## 📦 Phase 8: Build & Deployment

### Goals
- Package the service for deployment
- Provide run instructions

### Tasks
1. **Makefile** (`Makefile`)
   - `make build` - Compile binary
   - `make run` - Run service
   - `make test` - Run tests
   - `make clean` - Clean build artifacts

2. **Docker Support** (Optional)
   - `Dockerfile` for containerization
   - `docker-compose.yml` for local development

3. **Documentation**
   - Create `Go-service/README.md` with:
     - Setup instructions
     - Environment variables
     - API documentation
     - Testing procedures
     - Contributing guidelines

---

## 🏆 Best Practices Checklist

### Code Quality
- [ ] Follow Go naming conventions (PascalCase for exported, camelCase for internal)
- [ ] No unnecessary exports or public functions
- [ ] Use interfaces for dependency injection
- [ ] Consistent error handling
- [ ] Proper logging throughout

### Architecture
- [ ] Layered architecture (handler → service → entity)
- [ ] Single responsibility per file/function
- [ ] No circular dependencies
- [ ] Services use interfaces in constructors
- [ ] Handlers use structs (not interfaces)

### Testing
- [ ] Aim for >70% code coverage
- [ ] Mock external dependencies
- [ ] Test error scenarios
- [ ] Integration tests for happy path

### Documentation
- [ ] Clear comments for exported functions
- [ ] README with setup and usage
- [ ] API documentation
- [ ] Environment variables documented

### Security
- [ ] Validate input parameters
- [ ] Handle timeouts for external API calls
- [ ] Secure PDF generation (no injection vulnerabilities)
- [ ] Error messages don't leak sensitive info
- [ ] Proper HTTP headers

### Performance
- [ ] Efficient PDF generation
- [ ] Reasonable API call timeouts
- [ ] Consider caching (optional, future enhancement)

---

## 📊 Success Criteria

✅ **Functional Requirements**
- [x] Go service running on configured port
- [x] Endpoint `/api/v1/students/:id/report` returns PDF
- [x] PDF contains correct student data from Node.js API
- [x] Service handles errors gracefully

✅ **Non-Functional Requirements**
- [x] Follows Go best practices
- [x] Proper project structure
- [x] Code is well-tested
- [x] Documentation is complete
- [x] No direct database access (API-only)

---

## 🔗 Dependencies & Prerequisites

- **Go 1.19+** installed
- **Node.js backend** running on `:5007`
- **PostgreSQL** database seeded with student data
- **PDF library** for Go (gofpdf or pdfme)
- **HTTP client** for API consumption
- **dotenv** for configuration management

---

## 📝 Notes

- Follow the repository rules from `rules.md` strictly
- Layer isolation is critical: services don't call other services
- Always use interfaces in service constructors for testability
- Keep functions small and focused
- Don't over-engineer; simplicity is better
- Git commit regularly with meaningful messages
