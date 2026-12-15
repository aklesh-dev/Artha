package dto

// GenerateReportRequest validates the POST /generate payload
type GenerateReportRequest struct {
	TemplateName    string `json:"template_name" binding:"required,min=2,max=50"`
	TemplateVersion string `json:"template_version" binding:"required,semver"`
}

// GenerateReportResponse is returned on successful generation
type GenerateReportResponse struct {
	ReportID    string `json:"report_id"`
	PdfURL      string `json:"pdf_url"`
	Status      string `json:"status"`
	GeneratedAt string `json:"generated_at"` // RFC3339 string
}
