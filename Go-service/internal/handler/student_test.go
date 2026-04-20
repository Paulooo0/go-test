package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/Paulooo0/go-test/internal/domain/entity"
	"github.com/Paulooo0/go-test/internal/service/authservice"
	"github.com/Paulooo0/go-test/internal/service/reportservice"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

// MockAuthService for testing
type MockAuthService struct {
	shouldFail bool
}

func (m *MockAuthService) GetTokens(username, password string) (authservice.AuthTokens, error) {
	if m.shouldFail {
		return authservice.AuthTokens{}, fmt.Errorf("mock auth failed")
	}
	return authservice.AuthTokens{
		AccessToken:  "mock-access-token",
		RefreshToken: "mock-refresh-token",
		CSRFToken:    "mock-csrf-token",
	}, nil
}

func (m *MockAuthService) GetToken(username, password string) (string, error) {
	if m.shouldFail {
		return "", fmt.Errorf("mock auth failed")
	}
	return "mock-access-token", nil
}

func TestGetStudentReport_Success(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	testBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		student := entity.Student{
			ID:        1,
			FirstName: "John",
			LastName:  "Doe",
			Email:     "john@example.com",
			Phone:     "1234567890",
			RollNo:    "A001",
			Class:     "10",
			Section:   "A",
			DOB:       "2008-01-15",
			Gender:    "Male",
			Address:   "123 Main St",
			CreatedAt: "2024-01-01",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(student)
	}))
	defer testBackend.Close()

	reportService := reportservice.NewReportService(logger)
	mockAuth := &MockAuthService{}
	handler := NewStudentHandler(logger, testBackend.URL, "admin@test.com", "password", mockAuth, reportService)

	router := chi.NewRouter()
	router.Get("/api/v1/students/{id}/report", handler.GetStudentReport)

	req := httptest.NewRequest("GET", "/api/v1/students/1/report", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, strings.Contains(w.Header().Get("Content-Type"), "application/pdf"))
	assert.True(t, strings.Contains(w.Header().Get("Content-Disposition"), "attachment"))
	assert.NotEmpty(t, w.Body.Bytes())
}

func TestGetStudentReport_InvalidStudentID(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	reportService := reportservice.NewReportService(logger)
	mockAuth := &MockAuthService{}
	handler := NewStudentHandler(logger, "http://localhost:5007", "admin@test.com", "password", mockAuth, reportService)

	router := chi.NewRouter()
	router.Get("/api/v1/students/{id}/report", handler.GetStudentReport)

	req := httptest.NewRequest("GET", "/api/v1/students/invalid/report", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp map[string]string
	json.NewDecoder(w.Body).Decode(&errResp)
	assert.NotEmpty(t, errResp["error"])
}

func TestGetStudentReport_StudentNotFound(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	testBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer testBackend.Close()

	reportService := reportservice.NewReportService(logger)
	mockAuth := &MockAuthService{}
	handler := NewStudentHandler(logger, testBackend.URL, "admin@test.com", "password", mockAuth, reportService)

	router := chi.NewRouter()
	router.Get("/api/v1/students/{id}/report", handler.GetStudentReport)

	req := httptest.NewRequest("GET", "/api/v1/students/99999/report", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetStudentReport_BackendError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	testBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer testBackend.Close()

	reportService := reportservice.NewReportService(logger)
	mockAuth := &MockAuthService{}
	handler := NewStudentHandler(logger, testBackend.URL, "admin@test.com", "password", mockAuth, reportService)

	router := chi.NewRouter()
	router.Get("/api/v1/students/{id}/report", handler.GetStudentReport)

	req := httptest.NewRequest("GET", "/api/v1/students/1/report", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestFetchStudent_Success(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	testBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		student := entity.Student{
			ID:        1,
			FirstName: "Test",
			LastName:  "User",
			Email:     "test@example.com",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(student)
	}))
	defer testBackend.Close()

	reportService := reportservice.NewReportService(logger)
	mockAuth := &MockAuthService{}
	handler := NewStudentHandler(logger, testBackend.URL, "admin@test.com", "password", mockAuth, reportService)

	student, err := handler.fetchStudent("1")

	assert.NoError(t, err)
	assert.NotNil(t, student)
	assert.Equal(t, 1, student.ID)
	assert.Equal(t, "Test", student.FirstName)
}

func TestFetchStudent_NotFound(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	testBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer testBackend.Close()

	reportService := reportservice.NewReportService(logger)
	mockAuth := &MockAuthService{}
	handler := NewStudentHandler(logger, testBackend.URL, "admin@test.com", "password", mockAuth, reportService)

	student, err := handler.fetchStudent("99999")

	assert.NoError(t, err)
	assert.Nil(t, student)
}

func TestFetchStudent_InvalidJSON(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	testBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("invalid json"))
	}))
	defer testBackend.Close()

	reportService := reportservice.NewReportService(logger)
	mockAuth := &MockAuthService{}
	handler := NewStudentHandler(logger, testBackend.URL, "admin@test.com", "password", mockAuth, reportService)

	student, err := handler.fetchStudent("1")

	assert.Error(t, err)
	assert.Nil(t, student)
}

func TestErrorResponse(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	reportService := reportservice.NewReportService(logger)
	mockAuth := &MockAuthService{}
	handler := NewStudentHandler(logger, "http://localhost:5007", "admin@test.com", "password", mockAuth, reportService)

	w := httptest.NewRecorder()
	handler.errorResponse(w, http.StatusBadRequest, "Test error message")

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp map[string]string
	err := json.NewDecoder(w.Body).Decode(&errResp)
	assert.NoError(t, err)
	assert.Equal(t, "Test error message", errResp["error"])
}
