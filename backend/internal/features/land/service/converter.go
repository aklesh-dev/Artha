package service

import (
	"fmt"

	"github.com/aklesh-dev/artha/internal/features/land/domain"
)

// Nepal sub-unit ratios used by the two measurement systems.
const (
	dhurPerKatha   = 20.0 // 1 Katha = 20 Dhur (Terai), i.e. 1 Dhur = 0.05 Katha
	bighaToKatha   = 20.0 // 1 Bigha = 20 Katha (Terai)
	aanaPerRopani  = 16.0 // 1 Ropani = 16 Aana (Hilly)
	paisaPerRopani = 64.0 // 1 Ropani = 64 Paisa (Hilly)
	damPerRopani   = 256.0
)

// ConversionConfig holds district-specific factors (loaded from JSONB config)
type ConversionConfig struct {
	TeraiSqFtPerKatha  float64 // Default: 3645.0
	HillySqFtPerRopani float64 // Default: 5476.0
}

// DefaultConfig returns Nepal standard conversion factors
func DefaultConfig() ConversionConfig {
	return ConversionConfig{
		TeraiSqFtPerKatha:  3645.0,
		HillySqFtPerRopani: 5476.0,
	}
}

// ConvertToSqFt normalizes any unit system to square feet
func ConvertToSqFt(system domain.MeasurementSystem, units domain.RawUnits, config ConversionConfig) (float64, error) {
	switch system {
	case domain.SystemTerai:
		return convertTeraiToSqFt(units, config.TeraiSqFtPerKatha), nil
	case domain.SystemHilly:
		return convertHillyToSqFt(units, config.HillySqFtPerRopani), nil
	default:
		return 0.0, fmt.Errorf("unsupported measurement system: %s", system)
	}
}

// convertTeraiToSqFt: Bigha-Katha-Dhur → sq. ft.
// Formula: total_katha = (bigha×20) + katha + (dhur×0.05)
func convertTeraiToSqFt(units domain.RawUnits, sqFtPerKatha float64) float64 {
	totalKatha := float64(derefInt(units.Bigha))*bighaToKatha +
		float64(derefInt(units.Katha)) +
		derefFloat(units.Dhur)/dhurPerKatha // 1 Dhur = 1/20 Katha = 0.05 Katha
	return totalKatha * sqFtPerKatha
}

// convertHillyToSqFt: Ropani-Aana-Paisa-Dam → sq. ft.
// Formula: total_ropani = ropani + (aana/16) + (paisa/64) + (dam/256)
func convertHillyToSqFt(units domain.RawUnits, sqFtPerRopani float64) float64 {
	totalRopani := float64(derefInt(units.Ropani)) +
		float64(derefInt(units.Aana))/aanaPerRopani +
		float64(derefInt(units.Paisa))/paisaPerRopani +
		derefFloat(units.Dam)/damPerRopani
	return totalRopani * sqFtPerRopani
}

// FormatBreakdown creates a human-readable unit string for PDF reports.
func FormatBreakdown(system domain.MeasurementSystem, units domain.RawUnits, totalSqFt float64) string {
	if system == domain.SystemTerai {
		return fmt.Sprintf("%d Bigha %d Katha %.2f Dhur = %.2f sq. ft.",
			derefInt(units.Bigha), derefInt(units.Katha), derefFloat(units.Dhur), totalSqFt)
	}
	return fmt.Sprintf("%d Ropani %d Aana %d Paisa %.2f Dam = %.2f sq. ft.",
		derefInt(units.Ropani), derefInt(units.Aana), derefInt(units.Paisa), derefFloat(units.Dam), totalSqFt)
}

func derefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func derefFloat(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}
