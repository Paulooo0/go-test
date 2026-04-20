package reportservice

import (
	"log/slog"
	"os"
	"testing"

	"github.com/Paulooo0/go-test/internal/domain/entity"
	"github.com/stretchr/testify/assert"
)

func TestGeneratePDF_Success(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewReportService(logger)

	student := &entity.Student{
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

	pdf, err := service.GeneratePDF(student)

	assert.NoError(t, err)
	assert.NotNil(t, pdf)
	assert.NotEmpty(t, pdf)
	if len(pdf) >= 4 {
		assert.Equal(t, "%PDF", string(pdf[:4]))
	}
}

func TestGeneratePDF_NilStudent(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewReportService(logger)

	pdf, err := service.GeneratePDF(nil)

	assert.Error(t, err)
	assert.Nil(t, pdf)
}

func TestGeneratePDF_WithSpecialCharacters(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewReportService(logger)

	student := &entity.Student{
		ID:        2,
		FirstName: "José",
		LastName:  "García",
		Email:     "jose@example.com",
		Phone:     "+34-999-888-777",
		RollNo:    "A002",
		Class:     "11",
		Section:   "B",
		DOB:       "2007-06-20",
		Gender:    "Male",
		Address:   "Avenida Principal, 456",
		CreatedAt: "2024-01-02",
	}

	pdf, err := service.GeneratePDF(student)

	assert.NoError(t, err)
	assert.NotNil(t, pdf)
	assert.NotEmpty(t, pdf)
}

func TestStudentGetFullName(t *testing.T) {
	tests := []struct {
		firstName string
		lastName  string
		expected  string
	}{
		{"John", "Doe", "John Doe"},
		{"Jane", "Smith", "Jane Smith"},
		{"", "Only", " Only"},
	}

	for _, tt := range tests {
		student := &entity.Student{
			FirstName: tt.firstName,
			LastName:  tt.lastName,
		}
		result := student.GetFullName()
		assert.Equal(t, tt.expected, result)
	}
}
