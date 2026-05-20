package domain

import (
	"context"
	"time"
)

// MeasurementSystem defines the two Nepal land unit systems
type MeasurementSystem string

const (
	SystemTerai MeasurementSystem = "terai"
	SystemHilly MeasurementSystem = "hilly"
)

// RawUnits holds the flexible input structure for either system
// Stored as JSONB in DB
type RawUnits struct {
	// Terai fields
	Bigha *int     `json:"bigha,omitempty"`
	Katha *int     `json:"katha,omitempty"`
	Dhur  *float64 `json:"dhur,omitempty"`

	// Hilly fields
	Ropani *int     `json:"ropani,omitempty"`
	Aana   *int     `json:"aana,omitempty"`
	Paisa  *int     `json:"paisa,omitempty"`
	Dam    *float64 `json:"dam,omitempty"`
}

// LandAssessment represents a complete land valuation record
type LandAssessment struct {
	ID                    string            `json:"id"`
	CaseID                string            `json:"case_id"`
	MeasurementSystem     MeasurementSystem `json:"measurement_system"`
	RawUnits              RawUnits          `json:"raw_units"`
	TotalSqFt             float64           `json:"total_sqft"`
	ConversionFactor      float64           `json:"conversion_factor"`
	GovernmentValuation   *float64          `json:"government_valuation,omitempty"`
	CommercialValuation   *float64          `json:"commercial_valuation,omitempty"`
	FairMarketValue       *float64          `json:"fair_market_value,omitempty"`
	DistressValue         *float64          `json:"distress_value,omitempty"`
	ValuationRulesVersion string            `json:"valuation_rules_version"`
	DistrictCode          *string           `json:"district_code,omitempty"`
	CreatedAt             time.Time         `json:"created_at"`
	UpdatedAt             time.Time         `json:"updated_at"`
}

// LandRepository defines the contract for data access
type LandRepository interface {
	Create(ctx context.Context, assessment *LandAssessment) error
	GetByCaseID(ctx context.Context, caseID string) (*LandAssessment, error)
	Update(ctx context.Context, assessment *LandAssessment) error
}
