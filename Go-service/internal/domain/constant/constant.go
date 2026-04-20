package constant

const (
	DefaultPageSize   = "A4"
	DefaultMargin     = 15.0
	DefaultFontSize   = 12
	PDFFilenamePrefix = "student_report_"
	PDFFileExtension  = ".pdf"
)

// API Endpoints
const (
	StudentEndpointPath = "/api/v1/students"
	ReportEndpointPath  = "/api/v1/students/:id/report"
)

// HTTP
const (
	ContentTypePDF             = "application/pdf"
	ContentDispositionTemplate = "attachment; filename=%s"
	DefaultHTTPTimeout         = 30 // seconds
	DefaultMaxIdleConnections  = 100
	DefaultMaxOpenConnections  = 100
)
