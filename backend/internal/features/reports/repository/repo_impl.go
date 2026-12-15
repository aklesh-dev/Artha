package repository

import (
	"context"
	"fmt"

	"github.com/aklesh-dev/artha/internal/features/reports/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgxReportRepo struct {
	pool *pgxpool.Pool
}

// NewPgxReportRepo creates a new repository instance
func NewPgxReportRepo(pool *pgxpool.Pool) domain.ReportRepository {
	return &pgxReportRepo{pool: pool}
}

// Create inserts a new report record
func (r *pgxReportRepo) Create(ctx context.Context, report *domain.Report) error {
	const query = `
		INSERT INTO reports (
			id, case_id, template_name, template_version, status, 
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		report.ID,
		report.CaseID,
		report.TemplateName,
		report.TemplateVersion,
		report.Status,
	)
	return err
}

// GetByCaseID fetches the latest report for a case
func (r *pgxReportRepo) GetByCaseID(ctx context.Context, caseID string) (*domain.Report, error) {
	const query = `
		SELECT id, case_id, template_name, template_version, 
		       cloudinary_public_id, pdf_secure_url, pdf_bytes,
		       generated_by, generated_at, status, error_message,
		       created_at, updated_at
		FROM reports 
		WHERE case_id = $1 
		ORDER BY created_at DESC 
		LIMIT 1
	`
	row := r.pool.QueryRow(ctx, query, caseID)

	var rep domain.Report
	err := row.Scan(
		&rep.ID, &rep.CaseID, &rep.TemplateName, &rep.TemplateVersion,
		&rep.CloudinaryPublicID, &rep.PdfSecureURL, &rep.PdfBytes,
		&rep.GeneratedBy, &rep.GeneratedAt, &rep.Status, &rep.ErrorMessage,
		&rep.CreatedAt, &rep.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch report: %w", err)
	}
	return &rep, nil
}

// UpdateStatus modifies status + optional error message
func (r *pgxReportRepo) UpdateStatus(ctx context.Context, id string, status domain.ReportStatus, errorMsg *string) error {
	const query = `
		UPDATE reports 
		SET status = $1, error_message = $2, updated_at = NOW() 
		WHERE id = $3
	`
	_, err := r.pool.Exec(ctx, query, status, errorMsg, id)
	return err
}

// UpdateWithPDF updates report after successful PDF generation
func (r *pgxReportRepo) UpdateWithPDF(ctx context.Context, id, publicID, secureURL string, bytes int64, generatedBy *string) error {
	const query = `
		UPDATE reports 
		SET cloudinary_public_id = $1, pdf_secure_url = $2, pdf_bytes = $3,
		    generated_by = $4, generated_at = NOW(), status = $5, updated_at = NOW()
		WHERE id = $6
	`
	_, err := r.pool.Exec(ctx, query,
		publicID, secureURL, bytes, generatedBy, domain.StatusCompleted, id,
	)
	return err
}
