package domain

import (
	"context"
	"time"
)

// ReportStatus defines the lifecycle of a generated report
type ReportStatus string

const (
	StatusPending    ReportStatus = "pending"
	StatusGenerating ReportStatus = "generating"
	StatusCompleted  ReportStatus = "completed"
	StatusFailed     ReportStatus = "failed"
)

// Report maps to the PostgreSQL 'reports' table
type Report struct {
	ID                 string       `json:"id"`
	CaseID             string       `json:"case_id"`
	TemplateName       string       `json:"template_name"`
	TemplateVersion    string       `json:"template_version"`
	CloudinaryPublicID string       `json:"cloudinary_public_id,omitempty"`
	PdfSecureURL       string       `json:"pdf_secure_url,omitempty"`
	PdfBytes           int64        `json:"pdf_bytes,omitempty"`
	GeneratedBy        *string      `json:"generated_by,omitempty"`
	GeneratedAt        *time.Time   `json:"generated_at,omitempty"`
	Status             ReportStatus `json:"status"`
	ErrorMessage       *string      `json:"error_message,omitempty"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
}

// ReportData is injected into HTML templates (dynamic content only)
type ReportData struct {
	// Case metadata
	CaseID      string
	BankName    string
	Branch      string
	ClientName  string
	KittaNumber string

	// Land assessment
	MeasurementSystem string
	LandBreakdown     string // "1 Bigha 5 Katha = 10,935.00 sq. ft."
	TotalSqFt         float64

	// Valuation results (NPR)
	GovernmentValuation float64
	CommercialValuation float64
	FairMarketValue     float64
	DistressValue       float64

	// Document URLs (Cloudinary)
	PatraURL    string
	LalpurjaURL string

	// Company + compliance
	CompanyName     string
	EngineerName    string
	EngineerLicense string
	ReportDate      string // "May 22, 2026"
	ValidityPeriod  string // "Valid for 6 months from date of issue"
	NRBDisclaimer   string

	// Pre-calculated values for template use
	DistressPercentage float64 // e.g., 80.0
	FMVFormatted       string  // e.g., "23,510,250.00"
	DVFormatted        string  // e.g., "18,808,200.00"
}

// ReportRepository defines the contract for report data access.
type ReportRepository interface {
	Create(ctx context.Context, report *Report) error
	GetByCaseID(ctx context.Context, caseID string) (*Report, error)
	UpdateStatus(ctx context.Context, id string, status ReportStatus, errorMsg *string) error
	UpdateWithPDF(ctx context.Context, id, publicID, secureURL string, bytes int64, generatedBy *string) error
}
