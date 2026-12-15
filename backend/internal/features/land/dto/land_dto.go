package dto

import "github.com/aklesh-dev/artha/internal/features/land/domain"

// CreateLandRequest validates incoming land assessment data
type CreateLandRequest struct {
	MeasurementSystem domain.MeasurementSystem `json:"measurement_system" validate:"required,oneof=terai hilly"`
	RawUnits          domain.RawUnits          `json:"raw_units" validate:"required"`
	DistrictCode      *string                  `json:"district_code,omitempty"`

	// Optional: Override rates for this specific case
	GovernmentRatePerUnit *float64 `json:"government_rate_per_unit,omitempty"`
	MarketRatePerUnit     *float64 `json:"market_rate_per_unit,omitempty"`
	DistressPercentage    *float64 `json:"distress_percent,omitempty" binding:"omitempty,gte=0,lte=100"`
}

// CalculateValuationResponse returns the full valuation breakdown
type CalculateValuationResponse struct {
	TotalSqFt           float64 `json:"total_sqft"`
	ConversionFactor    float64 `json:"conversion_factor"`
	GovernmentValuation float64 `json:"government_valuation"`
	CommercialValuation float64 `json:"commercial_valuation"`
	FairMarketValue     float64 `json:"fair_market_value"`
	DistressValue       float64 `json:"distress_value"`
	Breakdown           string  `json:"breakdown"` // Human-readable : "2 Bigha 3 Katha 12.5 Dhur = 10,935.00 sq. ft."
}

// NewValuationResponse maps a persisted LandAssessment to its API response,
// safely flattening optional valuation pointers.
func NewValuationResponse(a *domain.LandAssessment, breakdown string) CalculateValuationResponse {
	return CalculateValuationResponse{
		TotalSqFt:           a.TotalSqFt,
		ConversionFactor:    a.ConversionFactor,
		GovernmentValuation: deref(a.GovernmentValuation),
		CommercialValuation: deref(a.CommercialValuation),
		FairMarketValue:     deref(a.FairMarketValue),
		DistressValue:       deref(a.DistressValue),
		Breakdown:           breakdown,
	}
}

func deref(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}
