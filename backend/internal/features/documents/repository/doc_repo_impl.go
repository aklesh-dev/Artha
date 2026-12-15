package repository

import (
	"context"

	"github.com/aklesh-dev/artha/internal/features/documents/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgxDocRepo struct {
	pool *pgxpool.Pool
}

func NewPgxDocRepo(pool *pgxpool.Pool) domain.DocumentRepository {
	return &pgxDocRepo{pool: pool}
}

func (r *pgxDocRepo) Create(ctx context.Context, doc *domain.Document) error {
	// Generate UUID if not already set
	if doc.ID == "" {
		doc.ID = uuid.New().String()
	}

	const query = `
		INSERT INTO documents (id, case_id, document_type, public_id, secure_url, format, bytes, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		doc.ID, doc.CaseID, doc.DocumentType, doc.PublicID, doc.SecureURL, doc.Format, doc.Bytes, doc.CreatedAt,
	)

	return err
}

func (r *pgxDocRepo) GetByCaseID(ctx context.Context, caseID string) ([]domain.Document, error) {
	const query = `SELECT id, case_id, document_type, public_id, secure_url, format, bytes, created_at FROM documents WHERE case_id = $1`

	rows, err := r.pool.Query(ctx, query, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []domain.Document
	for rows.Next() {
		var doc domain.Document
		if err := rows.Scan(&doc.ID, &doc.CaseID, &doc.DocumentType, &doc.PublicID, &doc.SecureURL, &doc.Format, &doc.Bytes, &doc.CreatedAt); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, rows.Err()
}
