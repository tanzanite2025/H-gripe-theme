package main

import (
	"testing"

	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
)

func TestVerifiedBuiltinRoadBikeWheelSizeSeedsUseExplicitMarketAndPositionSources(t *testing.T) {
	seeds := verifiedBuiltinRoadBikeWheelSizeSeeds()
	if len(seeds) != 2 {
		t.Fatalf("wheel-size seed count = %d, want 2 source-verified models", len(seeds))
	}
	for _, seed := range seeds {
		if seed.WheelSize != "700C" {
			t.Errorf("%s %s wheel size = %q, want source-stated 700C", seed.BrandName, seed.ModelName, seed.WheelSize)
		}
		if seed.FrameStandard != "rear_ta_12x142" || seed.ForkStandard != "front_ta_12x100" {
			t.Errorf("%s %s expected road-disc frame/fork axle standards, got %q/%q", seed.BrandName, seed.ModelName, seed.FrameStandard, seed.ForkStandard)
		}
		if seed.FrameSource.SourceType == "" || seed.FrameSource.ApplicabilityScope == "" || seed.ForkSource.SourceType == "" || seed.ForkSource.ApplicabilityScope == "" {
			t.Errorf("%s %s is missing position-specific source scope", seed.BrandName, seed.ModelName)
		}
		if seed.ReviewNotes == "" {
			t.Errorf("%s %s is missing source review notes", seed.BrandName, seed.ModelName)
		}
	}
	if seeds[0].BrandName != "Giant" || seeds[0].YearMode != fitmentcatalogdomain.YearModeSingle || seeds[0].MarketCode != "TW" {
		t.Errorf("first seed must be the 2026 Taiwan Giant model, got %+v", seeds[0])
	}
	if seeds[1].BrandName != "Trek" || seeds[1].YearMode != fitmentcatalogdomain.YearModeRange || seeds[1].MarketCode != "US" {
		t.Errorf("second seed must be the US Trek model-year range, got %+v", seeds[1])
	}
}
