package reportservice

import (
	"bytes"
	"fmt"
	"log/slog"

	"github.com/Paulooo0/go-test/internal/domain/constant"
	"github.com/Paulooo0/go-test/internal/domain/entity"
	"github.com/jung-kurt/gofpdf"
)

type ReportService interface {
	GeneratePDF(student *entity.Student) ([]byte, error)
}

type reportService struct {
	logger *slog.Logger
}

func NewReportService(logger *slog.Logger) ReportService {
	return &reportService{
		logger: logger,
	}
}

func (rs *reportService) GeneratePDF(student *entity.Student) ([]byte, error) {
	if student == nil {
		rs.logger.Error("student is nil")
		return nil, constant.ErrFailedToGeneratePDF
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)

	pdf.Cell(0, 10, "Student Report")
	pdf.Ln(15)

	pdf.SetFont("Arial", "B", 12)
	rs.addField(pdf, "Name:", student.GetFullName())
	rs.addField(pdf, "Email:", student.Email)
	rs.addField(pdf, "Phone:", student.Phone)
	rs.addField(pdf, "Roll No:", student.RollNo)
	rs.addField(pdf, "Class:", student.Class)
	rs.addField(pdf, "Section:", student.Section)
	rs.addField(pdf, "Date of Birth:", student.DOB)
	rs.addField(pdf, "Gender:", student.Gender)
	rs.addField(pdf, "Address:", student.Address)

	pdf.SetFont("Arial", "I", 8)
	pdf.Ln(10)
	pdf.Cell(0, 10, "Generated: "+student.CreatedAt)

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		rs.logger.Error("failed to generate PDF", "error", err)
		return nil, fmt.Errorf("%w: %v", constant.ErrFailedToGeneratePDF, err)
	}

	rs.logger.Info("successfully generated PDF report", "studentID", student.ID)
	return buf.Bytes(), nil
}

func (rs *reportService) addField(pdf *gofpdf.Fpdf, label, value string) {
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(40, 10, label)
	pdf.SetFont("Arial", "", 10)
	pdf.Cell(0, 10, value)
	pdf.Ln(8)
}
