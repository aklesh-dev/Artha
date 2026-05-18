package repository

import (
	"context"

	"github.com/aklesh-dev/artha/internal/features/cases/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgxCaseRepo struct {
	pool *pgxpool.Pool
}

func NewPgxCaseRepo(pool *pgxpool.Pool) domain.CaseRepository {
	return &pgxCaseRepo{pool: pool}
}

func (r *pgxCaseRepo) Create(ctx context.Context, c *domain.Case) error {
	query := `INSERT INTO cases (id, bank_name, branch, client_name, kitta_number, status, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())`

	_, err := r.pool.Exec(ctx, query, c.ID, c.BankName, c.Branch, c.ClientName, c.KittaNumber, c.Status)
	return err
}

func (r *pgxCaseRepo) GetById(ctx context.Context, id string) (*domain.Case, error) {
	query := `SELECT id, bank_name, branch, client_name, kitta_number, status, created_at, updated_at
			  FROM cases WHERE id = $1`
	row := r.pool.QueryRow(ctx, query, id)
	c := &domain.Case{}
	err := row.Scan(&c.ID, &c.BankName, &c.Branch, &c.ClientName, &c.KittaNumber, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func (r *pgxCaseRepo) List(ctx context.Context, page, limit int) ([]domain.Case, int, error) {
	// Pagination & count query implementation omitted for brevity
	return nil, 0, nil
}
