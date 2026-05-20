package service

import (
	"fmt"

	"github.com/aklesh-dev/artha/internal/features/land/domain"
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
func convertTeraiToSqFt(units domain.RawUnits, sqFtPerKatha float64) float64 {
	bigha := 0
	if units.Bigha != nil {
		bigha = *units.Bigha
	}

	katha := 0
	if units.Katha != nil {
		katha = *units.Katha
	}

	dhur := 0.0
	if units.Dhur != nil {
		dhur = *units.Dhur
	}

	// Formula: total_katha = (bigha×20) + katha + (dhur×0.05)
	totalKatha := (float64(bigha) * 20.0) + float64(katha) + (dhur * 0.05)
	return totalKatha * sqFtPerKatha
}

// convertHillyToSqFt: Ropani-Aana-Paisa-Dam → sq. ft.
func convertHillyToSqFt(units domain.RawUnits, sqFtPerRopani float64) float64 {
	ropani := 0
	if units.Ropani != nil {
		ropani = *units.Ropani
	}

	aana := 0
	if units.Aana != nil {
		aana = *units.Aana
	}

	paisa := 0
	if units.Paisa != nil {
		paisa = *units.Paisa
	}

	dam := 0.0
	if units.Dam != nil {
		dam = *units.Dam
	}

	// Formula: total_ropani = ropani + (aana/16) + (paisa/64) + (dam/256)
	totalRopani := float64(ropani) + float64(aana)/16.0 + float64(paisa)/64.0 + dam/256.0
	return totalRopani * sqFtPerRopani
}

// FormatBreakdown creates human-readable unit string for PDF reports
func FormatBreakdown(system domain.MeasurementSystem, units domain.RawUnits, totalSqFt float64) string {
	if system == domain.SystemTerai {
		b, k, d := 0, 0, 0.0
		if units.Bigha != nil {
			b = *units.Bigha
		}
		if units.Katha != nil {
			k = *units.Katha
		}
		if units.Dhur != nil {
			d = *units.Dhur
		}
		return fmt.Sprintf("%d Bigha %d Katha %.2f Dhur = %.2f sq. ft.", b, k, d, totalSqFt)
	}

	r, a, p, dm := 0, 0, 0, 0.0
	if units.Ropani != nil {
		r = *units.Ropani
	}
	if units.Aana != nil {
		a = *units.Aana
	}
	if units.Paisa != nil {
		p = *units.Paisa
	}
	if units.Dam != nil {
		dm = *units.Dam
	}
	return fmt.Sprintf("%d Ropani %d Aana %d Paisa %.2f Dam = %.2f sq. ft.", r, a, p, dm, totalSqFt)
}
