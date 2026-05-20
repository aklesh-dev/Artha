package service

import (
	"context"
	"fmt"

	"github.com/aklesh-dev/artha/internal/features/land/domain"
	"github.com/aklesh-dev/artha/internal/features/land/dto"
	"github.com/google/uuid"
)

type LandService struct {
	repo   domain.LandRepository
	config ConversionConfig
	rules  ValuationRules // Loaded from config/DB in production
}

func NewLandService(repo domain.LandRepository, config ConversionConfig, rules ValuationRules) *LandService {
	return &LandService{repo: repo, config: config, rules: rules}
}

func (s *LandService) CreateAssessment(ctx context.Context, caseID string, req dto.CreateLandRequest) (*domain.LandAssessment, error) {
	// 1️⃣ Convert units to sq. ft.
	totalSqFt, err := ConvertToSqFt(req.MeasurementSystem, req.RawUnits, s.config)
	if err != nil {
		return nil, fmt.Errorf("conversion failed: %w", err)
	}

	// 2️⃣ Calculate valuations
	govVal, commVal, fmv, dv := CalculateValuation(totalSqFt, s.rules, &req)

	// 3️⃣ Build assessment entity
	assessment := &domain.LandAssessment{
		ID:                    uuid.New().String(),
		CaseID:                caseID,
		MeasurementSystem:     req.MeasurementSystem,
		RawUnits:              req.RawUnits,
		TotalSqFt:             totalSqFt,
		ConversionFactor:      s.getConversionFactor(req.MeasurementSystem),
		GovernmentValuation:   &govVal,
		CommercialValuation:   &commVal,
		FairMarketValue:       &fmv,
		DistressValue:         &dv,
		ValuationRulesVersion: s.rules.Version,
		DistrictCode:          req.DistrictCode,
	}

	// 4️⃣ Save to DB
	if err := s.repo.Create(ctx, assessment); err != nil {
		return nil, fmt.Errorf("failed to save assessment: %w", err)
	}

	return assessment, nil
}

func (s *LandService) getConversionFactor(system domain.MeasurementSystem) float64 {
	if system == domain.SystemTerai {
		return s.config.TeraiSqFtPerKatha
	}
	return s.config.HillySqFtPerRopani
}
