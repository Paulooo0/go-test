package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Paulooo0/go-test/internal/domain/constant"
	"github.com/Paulooo0/go-test/internal/domain/entity"
	"github.com/Paulooo0/go-test/internal/service/authservice"
	"github.com/Paulooo0/go-test/internal/service/reportservice"
	"github.com/go-chi/chi/v5"
)

type StudentHandler struct {
	logger        *slog.Logger
	backendAPIURL string
	username      string
	password      string
	authService   authservice.AuthServiceInterface
	reportService reportservice.ReportService
}

func NewStudentHandler(logger *slog.Logger, backendAPIURL, username, password string, authService authservice.AuthServiceInterface, reportService reportservice.ReportService) *StudentHandler {
	return &StudentHandler{
		logger:        logger,
		backendAPIURL: backendAPIURL,
		username:      username,
		password:      password,
		authService:   authService,
		reportService: reportService,
	}
}

func (sh *StudentHandler) GetStudentReport(w http.ResponseWriter, r *http.Request) {
	studentIDStr := chi.URLParam(r, "id")
	if studentIDStr == "" {
		sh.logger.Warn("missing student ID parameter")
		sh.errorResponse(w, http.StatusBadRequest, "Student ID is required")
		return
	}

	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		sh.logger.Warn("invalid student ID format", "studentIDStr", studentIDStr, "error", err)
		sh.errorResponse(w, http.StatusBadRequest, "Invalid student ID format")
		return
	}

	student, err := sh.fetchStudent(studentIDStr)
	if err != nil {
		sh.logger.Error("failed to fetch student", "studentID", studentID, "error", err)
		sh.errorResponse(w, http.StatusInternalServerError, "Failed to fetch student data")
		return
	}

	if student == nil {
		sh.logger.Warn("student not found", "studentID", studentID)
		sh.errorResponse(w, http.StatusNotFound, "Student not found")
		return
	}

	pdfContent, err := sh.reportService.GeneratePDF(student)
	if err != nil {
		sh.logger.Error("failed to generate PDF", "studentID", studentID, "error", err)
		sh.errorResponse(w, http.StatusInternalServerError, "Failed to generate PDF report")
		return
	}

	filename := fmt.Sprintf("student_report_%d_%d.pdf", studentID, time.Now().Unix())
	w.Header().Set("Content-Type", constant.ContentTypePDF)
	w.Header().Set("Content-Disposition", fmt.Sprintf(constant.ContentDispositionTemplate, filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfContent)))

	if _, err := w.Write(pdfContent); err != nil {
		sh.logger.Error("failed to write PDF response", "error", err)
	}

	sh.logger.Info("successfully generated and sent student report", "studentID", studentID)
}

func (sh *StudentHandler) fetchStudent(studentID string) (*entity.Student, error) {
	// Get tokens for authentication
	tokens, err := sh.authService.GetTokens(sh.username, sh.password)
	if err != nil {
		sh.logger.Error("failed to get authentication tokens", "error", err)
		return nil, err
	}

	url := fmt.Sprintf("%s%s/%s", sh.backendAPIURL, constant.StudentEndpointPath, studentID)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	
	// Set both tokens as cookies
	req.AddCookie(&http.Cookie{
		Name:  "accessToken",
		Value: tokens.AccessToken,
	})
	req.AddCookie(&http.Cookie{
		Name:  "refreshToken",
		Value: tokens.RefreshToken,
	})
	
	if tokens.CSRFToken != "" {
		req.Header.Set("X-CSRF-Token", tokens.CSRFToken)
	}

	client := &http.Client{
		Timeout: time.Duration(constant.DefaultHTTPTimeout) * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		sh.logger.Error("failed to fetch from backend API", "url", url, "error", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		sh.logger.Error("unexpected response status from backend API", "statusCode", resp.StatusCode)
		return nil, fmt.Errorf("backend returned status %d", resp.StatusCode)
	}

	var student entity.Student
	if err := json.NewDecoder(resp.Body).Decode(&student); err != nil {
		sh.logger.Error("failed to decode student response", "error", err)
		return nil, err
	}

	return &student, nil
}

func (sh *StudentHandler) errorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
