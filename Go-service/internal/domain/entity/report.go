package entity

import "time"

// Report represents a generated PDF report
type Report struct {
	StudentID   int
	Filename    string
	Content     []byte
	GeneratedAt time.Time
}

// GetFilename returns the full filename for the report
func (r *Report) GetFilename() string {
	if r.Filename == "" {
		return "student_report_" + time.Now().Format("20060102150405") + ".pdf"
	}
	return r.Filename
}
