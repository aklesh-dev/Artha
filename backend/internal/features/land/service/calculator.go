package service

import (
	"github.com/aklesh-dev/artha/internal/features/land/dto"
)

// ValuationRules defines the JSONB schema for flexible calculation rules
type ValuationRules struct {
	Version               string         `json:"version"`                // e.g., "v1.2"
	GovernmentRatePerSqFt float64        `json:"gov_rate_per_sqft"`      // NRB published rate
	MarketRatePerSqFt     float64        `json:"market_rate_per_sqft"`   // Local commercial rate
	DistressPercentage    float64        `json:"distress_pct"`           // Default: 80.0
	DepreciationRules     map[string]any `json:"depreciation,omitempty"` // Future: building age, material, etc.
}

// CalculateValuation computes FMV and Distress Value
func CalculateValuation(totalSqFt float64, rules ValuationRules, overrides *dto.CreateLandRequest) (govVal, commVal, fmv, dv float64) {
	// 1️⃣ Apply case-specific overrides if provided
	govRate := rules.GovernmentRatePerSqFt
	if overrides.GovernmentRatePerUnit != nil {
		govRate = *overrides.GovernmentRatePerUnit
	}

	marketRate := rules.MarketRatePerSqFt
	if overrides.MarketRatePerUnit != nil {
		marketRate = *overrides.MarketRatePerUnit
	}

	distressPct := rules.DistressPercentage
	if overrides.DistressPercentage != nil {
		distressPct = *overrides.DistressPercentage
	}

	// 2️⃣ Calculate valuations
	govVal = totalSqFt * govRate
	commVal = totalSqFt * marketRate
	fmv = (govVal + commVal) / 2.0
	dv = fmv * (distressPct / 100.0)

	return
}
