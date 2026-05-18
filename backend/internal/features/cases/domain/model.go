package domain

import (
	"context"
	"time"
)

type Case struct {
	ID          string    `json:"id"`
	BankName    string    `json:"bank_name"`
	Branch      string    `json:"branch"`
	ClientName  string    `json:"client_name"`
	KittaNumber string    `json:"kitta_number"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at "`
	UpdatedAt   time.Time `json:"updated_at "`
}

type CaseRepository interface {
	Create(ctx context.Context, c *Case) error
	GetById(ctx context.Context, id string) (*Case, error)
	List(ctx context.Context, page, limit int) ([]Case, int, error)
}
