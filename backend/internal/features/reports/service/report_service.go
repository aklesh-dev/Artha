// internal/features/reports/service/report_service.go
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/aklesh-dev/artha/internal/features/reports/domain"
	"github.com/aklesh-dev/artha/internal/pkg/cloudinary"
	"github.com/google/uuid"
)

// ReportService orchestrates PDF generation
type ReportService struct {
	repo     domain.ReportRepository
	renderer *PDFRenderer
	cldSvc   *cloudinary.Service // ✅ Shared service (not DocumentService!)
}

// NewReportService creates a new instance
func NewReportService(
	repo domain.ReportRepository,
	renderer *PDFRenderer,
	cld *cloudinary.Service,
) *ReportService {
	return &ReportService{repo: repo, renderer: renderer, cldSvc: cld}
}

func (s *ReportService) GetByCaseID(ctx context.Context, caseID string) (*domain.Report, error) {
	return s.repo.GetByCaseID(ctx, caseID)
}

// GenerateReport executes the full pipeline
func (s *ReportService) GenerateReport(ctx context.Context, caseID, templateName, version string, adminID *string) (*domain.Report, error) {
	// 1. Create pending report record
	report := &domain.Report{
		ID:              uuid.New().String(),
		CaseID:          caseID,
		TemplateName:    templateName,
		TemplateVersion: version,
		Status:          domain.StatusGenerating,
	}
	if err := s.repo.Create(ctx, report); err != nil {
		return nil, fmt.Errorf("failed to create report record: %w", err)
	}

	// 2. Fetch data for template
	data, err := s.fetchReportData(ctx, caseID)
	if err != nil {
		_ = s.repo.UpdateStatus(ctx, report.ID, domain.StatusFailed, stringPtr(fmt.Sprintf("Data fetch failed: %v", err)))
		return nil, err
	}

	// 3. Render HTML → PDF
	pdfBytes, err := s.renderer.Render(ctx, templateName, version, data)
	if err != nil {
		_ = s.repo.UpdateStatus(ctx, report.ID, domain.StatusFailed, stringPtr(fmt.Sprintf("PDF render failed: %v", err)))
		return nil, err
	}

	// 4. Upload PDF to Cloudinary (resource_type = "raw" for PDFs)
	publicID := fmt.Sprintf("artha/reports/%s/%s", caseID, uuid.New().String())
	uploadResult, err := s.cldSvc.UploadRaw(ctx, pdfBytes, publicID, "raw", map[string]string{
		"transformation": "watermark_text:CONFIDENTIAL,gravity:south_east,opacity:30",
		"folder":         "artha/reports",
	})
	if err != nil {
		_ = s.repo.UpdateStatus(ctx, report.ID, domain.StatusFailed, stringPtr(fmt.Sprintf("Cloudinary upload failed: %v", err)))
		return nil, err
	}

	// 5. Update report with success metadata
	if err := s.repo.UpdateWithPDF(ctx, report.ID, uploadResult.PublicID, uploadResult.SecureURL, uploadResult.Bytes, adminID); err != nil {
		return nil, fmt.Errorf("failed to update report: %w", err)
	}

	// 6. Fetch updated report for response
	updated, err := s.repo.GetByCaseID(ctx, caseID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated report: %w", err)
	}

	return updated, nil
}

// fetchReportData aggregates case + land + documents (simplified for MVP)
func (s *ReportService) fetchReportData(ctx context.Context, caseID string) (*domain.ReportData, error) {
	// 🔹 In production: call cases/land/documents repositories
	// For now: return mock data (replace with real DB queries)
	distressPct := 80.0                         // Or fetch from rules/config
	fmvFormatted := formatCurrency(23510250.00) // Helper function
	dvFormatted := formatCurrency(18808200.00)

	return &domain.ReportData{
		CaseID:              caseID,
		BankName:            "Nabil Bank",
		Branch:              "Nawalparasi",
		ClientName:          "Ram Thapa",
		KittaNumber:         "45/12",
		MeasurementSystem:   "terai",
		LandBreakdown:       "1 Bigha 5 Katha 10.00 Dhur = 10,935.00 sq. ft.",
		TotalSqFt:           10935.00,
		GovernmentValuation: 16402500.00,
		CommercialValuation: 30618000.00,
		FairMarketValue:     23510250.00,
		DistressValue:       18808200.00,
		DistressPercentage:  distressPct,
		FMVFormatted:        fmvFormatted,
		DVFormatted:         dvFormatted,
		PatraURL:            "https://res.cloudinary.com/demo/raw/upload/artha/patra.pdf",
		LalpurjaURL:         "https://res.cloudinary.com/demo/raw/upload/artha/lalpurja.pdf",
		CompanyName:         "Hamro Engineering Consultancy",
		EngineerName:        "Er. Sita Sharma",
		EngineerLicense:     "NEC-12345",
		ReportDate:          time.Now().Format("January 2, 2006"),
		ValidityPeriod:      "Valid for 6 months from date of issue",
		NRBDisclaimer:       "This valuation is prepared in accordance with Nepal Rastra Bank Unified Directives, 2080. Not valid for legal proceedings without original seal.",
	}, nil
}

// Helper: convert string to *string
func stringPtr(s string) *string { return &s }

// Helper: format float as NPR currency string
func formatCurrency(amount float64) string {
	return fmt.Sprintf("%.2f", amount) // Simple: "1234567.89"
	// For fancy commas: use "golang.org/x/text/message" + "golang.org/x/text/language"
}
