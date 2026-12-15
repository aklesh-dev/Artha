package repository

import (
	"context"

	"github.com/aklesh-dev/artha/internal/features/land/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgxLandRepo struct {
	pool *pgxpool.Pool
}

func NewPgxLandRepo(pool *pgxpool.Pool) domain.LandRepository {
	return &pgxLandRepo{pool: pool}
}

func (r *pgxLandRepo) Create(ctx context.Context, assessment *domain.LandAssessment) error {
	const query = `
		INSERT INTO land_assessments (
			id, case_id, measurement_system, raw_units, total_sqft, 
			conversion_factor, government_valuation, commercial_valuation,
			fair_market_value, distress_value, valuation_rules_version, 
			district_code, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW(), NOW()
		)
	`
	_, err := r.pool.Exec(ctx, query,
		assessment.ID,
		assessment.CaseID,
		assessment.MeasurementSystem,
		assessment.RawUnits, // pgx auto-marshals struct to JSONB
		assessment.TotalSqFt,
		assessment.ConversionFactor,
		assessment.GovernmentValuation,
		assessment.CommercialValuation,
		assessment.FairMarketValue,
		assessment.DistressValue,
		assessment.ValuationRulesVersion,
		assessment.DistrictCode,
	)
	return err
}

func (r *pgxLandRepo) GetByCaseID(ctx context.Context, caseID string) (*domain.LandAssessment, error) {
	const query = `SELECT id, case_id, measurement_system, raw_units, total_sqft, 
		conversion_factor, government_valuation, commercial_valuation,
		fair_market_value, distress_value, valuation_rules_version, 
		district_code, created_at, updated_at 
		FROM land_assessments WHERE case_id = $1`

	row := r.pool.QueryRow(ctx, query, caseID)

	var a domain.LandAssessment
	err := row.Scan(
		&a.ID, &a.CaseID, &a.MeasurementSystem, &a.RawUnits, &a.TotalSqFt,
		&a.ConversionFactor, &a.GovernmentValuation, &a.CommercialValuation,
		&a.FairMarketValue, &a.DistressValue, &a.ValuationRulesVersion,
		&a.DistrictCode, &a.CreatedAt, &a.UpdatedAt,
	)
	return &a, err
}

func (r *pgxLandRepo) Update(ctx context.Context, assessment *domain.LandAssessment) error {
	// Todo: Implement update logic if needed in future
	return nil
}
