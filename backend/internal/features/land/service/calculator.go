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

// CalculateValuation computes government, commercial, fair-market and distress values.
// Case-specific overrides in req take precedence over the configured rules; when no
// override is provided the rule defaults are used.
func CalculateValuation(totalSqFt float64, rules ValuationRules, req *dto.CreateLandRequest) (govVal, commVal, fmv, dv float64) {
	govRate := rules.GovernmentRatePerSqFt
	marketRate := rules.MarketRatePerSqFt
	distressPct := rules.DistressPercentage

	if req != nil {
		if req.GovernmentRatePerUnit != nil {
			govRate = *req.GovernmentRatePerUnit
		}
		if req.MarketRatePerUnit != nil {
			marketRate = *req.MarketRatePerUnit
		}
		if req.DistressPercentage != nil {
			distressPct = *req.DistressPercentage
		}
	}

	govVal = totalSqFt * govRate
	commVal = totalSqFt * marketRate
	fmv = (govVal + commVal) / 2.0
	dv = fmv * (distressPct / 100.0)

	return govVal, commVal, fmv, dv
}
