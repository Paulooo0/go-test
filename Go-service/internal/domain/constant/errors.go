package constant

import "errors"

var (
	ErrStudentNotFound      = errors.New("student not found")
	ErrFailedToFetchStudent = errors.New("failed to fetch student from backend API")
	ErrFailedToGeneratePDF  = errors.New("failed to generate PDF report")
	ErrInvalidStudentID     = errors.New("invalid student ID")
	ErrBackendUnavailable   = errors.New("backend API is unavailable")
	ErrInternalServer       = errors.New("internal server error")
)
