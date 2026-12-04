package main

import (
	"testing"

	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
)

func TestVerifiedTrekMadoneSLRGen8FitmentSeedsUseOfficialYearRangeAndPositionStandards(t *testing.T) {
	seeds := verifiedTrekMadoneSLRGen8YearRangeFitmentSeeds()
	if len(seeds) != 2 {
		t.Fatalf("fitment seed count = %d, want 2", len(seeds))
	}
	if trekMadoneSLRGen8FirstModelYear != 2025 || trekMadoneSLRGen8LastModelYear != 2027 {
		t.Fatalf("Trek model year range = %d-%d, want 2025-2027", trekMadoneSLRGen8FirstModelYear, trekMadoneSLRGen8LastModelYear)
	}
	wantStandardByEntryType := map[string]string{
		"frame": "rear_ta_12x142",
		"fork":  "front_ta_12x100",
	}
	for _, seed := range seeds {
		if want, ok := wantStandardByEntryType[seed.EntryType]; !ok || seed.StandardCode != want {
			t.Errorf("seed %q standard = %q, want %q", seed.EntryType, seed.StandardCode, want)
		}
		if seed.ProductListingName != "Madone SLR 9 AXS Gen 8" {
			t.Errorf("seed %q product listing name = %q", seed.EntryType, seed.ProductListingName)
		}
		if seed.ManualScope == "" {
			t.Errorf("seed %q is missing its component-specific manual specification", seed.EntryType)
		}
		inputs := trekMadoneSLRGen8EvidenceInputs(seed)
		if len(inputs) != 2 {
			t.Errorf("seed %q has %d evidence sources, want product listing and service manual", seed.EntryType, len(inputs))
			continue
		}
		if inputs[0].SourceType != fitmentcatalogdomain.EvidenceSourceManufacturerProductPage || inputs[0].SourceURL != trekMadoneSLRGen8OfficialProductPageURL {
			t.Errorf("seed %q does not have the official Trek model-specific product page source", seed.EntryType)
		}
		if inputs[1].SourceType != fitmentcatalogdomain.EvidenceSourceManufacturerDocument || inputs[1].DocumentIdentifier != trekMadoneSLRGen8ServiceManualFile || inputs[1].PageReference == "" {
			t.Errorf("seed %q does not have the official Gen 8 service manual source and page references", seed.EntryType)
		}
	}
}

func TestVerifiedTrekMadoneSLRGen8ReviewCoversFitmentClaimScope(t *testing.T) {
	review := verifiedTrekMadoneSLRGen8EvidenceReviewInput()
	if review.ReviewStatus != fitmentcatalogdomain.EvidenceReviewVerified {
		t.Fatalf("review status = %q", review.ReviewStatus)
	}
	if len(review.ReviewedFields) != len(fitmentcatalogdomain.RequiredEvidenceReviewedFields) {
		t.Fatalf("reviewed field count = %d, want %d", len(review.ReviewedFields), len(fitmentcatalogdomain.RequiredEvidenceReviewedFields))
	}
	for index, field := range fitmentcatalogdomain.RequiredEvidenceReviewedFields {
		if review.ReviewedFields[index] != field {
			t.Errorf("reviewed field %d = %q, want %q", index, review.ReviewedFields[index], field)
		}
	}
	if review.ReviewNotes == "" {
		t.Fatal("review notes are required")
	}
}
