package productsuppliercost

import (
	"errors"
	"testing"
)

func TestCalculateProfitUsesCompleteSKUUnitCostAndCalculatesGrossMargin(t *testing.T) {
	unitCost := int64(5500)

	result, err := CalculateProfit(ProfitCalculationInput{
		ProductCode:     "RIM-001",
		ProductName:     "Carbon Rim",
		SellingCurrency: "USD",
		CostCurrency:    "USD",
		ListPriceMinor:  10000,
		UnitCostMinor:   &unitCost,
	})
	if err != nil {
		t.Fatalf("calculate profit: %v", err)
	}

	if result.Status != ProfitStatusReady {
		t.Fatalf("expected ready status, got %q with warnings %#v", result.Status, result.Warnings)
	}
	if result.EffectiveSellingPriceMinor != 10000 {
		t.Fatalf("expected effective selling price 10000, got %d", result.EffectiveSellingPriceMinor)
	}
	if result.UnitCostMinor == nil || *result.UnitCostMinor != 5500 {
		t.Fatalf("expected complete SKU unit cost 5500, got %#v", result.UnitCostMinor)
	}
	if result.GrossProfitMinor == nil || *result.GrossProfitMinor != 4500 {
		t.Fatalf("expected gross profit 4500, got %#v", result.GrossProfitMinor)
	}
	if result.GrossMarginBPS == nil || *result.GrossMarginBPS != 4500 {
		t.Fatalf("expected gross margin 4500 bps, got %#v", result.GrossMarginBPS)
	}
	if result.GrossMarginPercent == nil || *result.GrossMarginPercent != 45.00 {
		t.Fatalf("expected gross margin 45.00%%, got %#v", result.GrossMarginPercent)
	}
}

func TestCalculateProfitUsesCatalogPriceWithoutPromotionWarnings(t *testing.T) {
	unitCost := int64(4000)

	result, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "USD",
		ListPriceMinor:  10000,
		UnitCostMinor:   &unitCost,
	})
	if err != nil {
		t.Fatalf("calculate profit: %v", err)
	}

	if result.Status != ProfitStatusReady {
		t.Fatalf("expected warning status, got %q", result.Status)
	}
	if result.EffectiveSellingPriceMinor != 10000 {
		t.Fatalf("expected catalog price, got %d", result.EffectiveSellingPriceMinor)
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("expected no warnings, got %#v", result.Warnings)
	}
}

func TestCalculateProfitDistinguishesMissingUnitCostFromExplicitZero(t *testing.T) {
	missingResult, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "USD",
		ListPriceMinor:  10000,
	})
	if err != nil {
		t.Fatalf("calculate missing unit cost: %v", err)
	}
	if missingResult.Status != ProfitStatusMissingUnitCost {
		t.Fatalf("expected missing unit cost status, got %q", missingResult.Status)
	}
	if missingResult.UnitCostMinor != nil || missingResult.GrossProfitMinor != nil {
		t.Fatalf("missing unit cost must not produce monetary outputs: %#v", missingResult)
	}

	zero := int64(0)
	zeroResult, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "USD",
		ListPriceMinor:  10000,
		UnitCostMinor:   &zero,
	})
	if err != nil {
		t.Fatalf("calculate explicit zero unit cost: %v", err)
	}
	if zeroResult.Status != ProfitStatusReady {
		t.Fatalf("expected explicit zero unit cost to be valid, got %q", zeroResult.Status)
	}
	if zeroResult.UnitCostMinor == nil || *zeroResult.UnitCostMinor != 0 {
		t.Fatalf("expected zero SKU unit cost, got %#v", zeroResult.UnitCostMinor)
	}
	if zeroResult.GrossProfitMinor == nil || *zeroResult.GrossProfitMinor != 10000 {
		t.Fatalf("expected gross profit 10000, got %#v", zeroResult.GrossProfitMinor)
	}
}

func TestCalculateProfitRejectsCurrencyMismatchWithoutCalculating(t *testing.T) {
	unitCost := int64(5500)

	result, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "USD",
		CostCurrency:    "CNY",
		ListPriceMinor:  10000,
		UnitCostMinor:   &unitCost,
	})
	if err != nil {
		t.Fatalf("calculate currency mismatch: %v", err)
	}

	if result.Status != ProfitStatusCurrencyMismatch {
		t.Fatalf("expected currency mismatch, got %q", result.Status)
	}
	if result.GrossProfitMinor != nil || result.GrossMarginBPS != nil {
		t.Fatalf("currency mismatch must not calculate profit: %#v", result)
	}
}

func TestCalculateProfitRejectsNegativeCosts(t *testing.T) {
	negativeUnitCost := int64(-1)

	result, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "USD",
		ListPriceMinor:  10000,
		UnitCostMinor:   &negativeUnitCost,
	})
	if err != nil {
		t.Fatalf("calculate negative cost: %v", err)
	}
	if result.Status != ProfitStatusInvalidCost {
		t.Fatalf("expected invalid cost, got %q", result.Status)
	}
	if result.GrossProfitMinor != nil {
		t.Fatalf("invalid cost must not calculate profit: %#v", result.GrossProfitMinor)
	}
}

func TestCalculateProfitReportsNegativeGrossProfit(t *testing.T) {
	unitCost := int64(11000)

	result, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "USD",
		ListPriceMinor:  10000,
		UnitCostMinor:   &unitCost,
	})
	if err != nil {
		t.Fatalf("calculate negative gross profit: %v", err)
	}

	if result.Status != ProfitStatusWarning {
		t.Fatalf("expected warning status, got %q", result.Status)
	}
	if result.GrossProfitMinor == nil || *result.GrossProfitMinor != -1000 {
		t.Fatalf("expected gross profit -1000, got %#v", result.GrossProfitMinor)
	}
	if result.GrossMarginBPS == nil || *result.GrossMarginBPS != -1000 {
		t.Fatalf("expected gross margin -1000 bps, got %#v", result.GrossMarginBPS)
	}
	if !containsProfitWarning(result.Warnings, ProfitWarningNegativeGrossProfit) {
		t.Fatalf("expected negative gross profit warning, got %#v", result.Warnings)
	}
}

func TestCalculateProfitRoundsAccordingToCurrencyMinorUnits(t *testing.T) {
	unitCost := int64(1000)

	result, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "JPY",
		ListPriceMinor:  1501,
		UnitCostMinor:   &unitCost,
	})
	if err != nil {
		t.Fatalf("calculate JPY profit: %v", err)
	}

	if result.ListPriceMinor != 1501 {
		t.Fatalf("expected JPY list price 1501, got %d", result.ListPriceMinor)
	}
	if result.EffectiveSellingPriceMinor != 1501 {
		t.Fatalf("expected JPY effective price 1501, got %d", result.EffectiveSellingPriceMinor)
	}
	if result.UnitCostMinor == nil || *result.UnitCostMinor != 1000 {
		t.Fatalf("expected JPY unit cost 1000, got %#v", result.UnitCostMinor)
	}
	if result.GrossProfitMinor == nil || *result.GrossProfitMinor != 501 {
		t.Fatalf("expected JPY gross profit 501, got %#v", result.GrossProfitMinor)
	}
}

func TestCalculateProfitRejectsUnsupportedCurrency(t *testing.T) {
	_, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "XXX",
		ListPriceMinor:  10000,
	})
	if !errors.Is(err, ErrUnsupportedProfitCurrency) {
		t.Fatalf("expected unsupported currency error, got %v", err)
	}
}

func TestCalculateProfitRejectsInvalidSellingPrice(t *testing.T) {
	unitCost := int64(100)

	result, err := CalculateProfit(ProfitCalculationInput{
		SellingCurrency: "USD",
		ListPriceMinor:  0,
		UnitCostMinor:   &unitCost,
	})
	if err != nil {
		t.Fatalf("calculate invalid selling price: %v", err)
	}
	if result.Status != ProfitStatusInvalidSelling {
		t.Fatalf("expected invalid selling price, got %q", result.Status)
	}
}

func containsProfitWarning(warnings []string, expected string) bool {
	for _, warning := range warnings {
		if warning == expected {
			return true
		}
	}
	return false
}
