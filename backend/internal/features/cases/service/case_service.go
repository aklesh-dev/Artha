package service

import (
	"context"

	"github.com/aklesh-dev/artha/internal/features/cases/domain"
	"github.com/aklesh-dev/artha/internal/features/cases/dto"
	"github.com/google/uuid"
)

type CaseService struct {
	repo domain.CaseRepository
}

func NewCaseService(repo domain.CaseRepository) *CaseService {
	return &CaseService{repo: repo}
}

func (s *CaseService) Create(ctx context.Context, req dto.CreateCaseRequest) (*domain.Case, error) {
	// TODO: Check for existing case with same kitta_number if needed
	c := &domain.Case{
		ID:          uuid.New().String(),
		BankName:    req.BankName,
		Branch:      req.Branch,
		ClientName:  req.ClientName,
		KittaNumber: req.KittaNumber,
		Status:      "pending",
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CaseService) GetById(ctx context.Context, id string) (*domain.Case, error) {
	return s.repo.GetById(ctx, id)
}
