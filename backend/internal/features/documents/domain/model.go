package domain

import (
	"context"
	"time"
)

// Document represents an uploaded file (Patra/Lalpurja)
type Document struct {
	ID           string    `json:"id"`
	CaseID       string    `json:"case_id"`       // Foreign key to cases table
	DocumentType string    `json:"document_type"` // "patra" or "lalpurja"
	PublicID     string    `json:"public_id"`     // Cloudinary identifier
	SecureURL    string    `json:"secure_url"`    // HTTPS URL for access
	Format       string    `json:"format"`        // "pdf", "jpg", etc.
	Bytes        int64     `json:"bytes"`         // File size
	CreatedAt    time.Time `json:"created_at"`
}

// DocumentRepository defines the contract for data access
// Why interface? So we can swap PostgreSQL for mock during testing
type DocumentRepository interface {
	Create(ctx context.Context, doc *Document) error
	GetByCaseID(ctx context.Context, caseID string) ([]Document, error)
}
