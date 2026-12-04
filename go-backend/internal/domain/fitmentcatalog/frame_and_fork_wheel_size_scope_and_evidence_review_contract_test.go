package fitmentcatalog

import (
	"strings"
	"testing"
)

func TestFrameAndForkFitmentWheelSizeIsNormalizedAndBounded(t *testing.T) {
	frame := &FrameFitmentEntry{BrandName: "Trek", ModelName: "Madone", YearMode: YearModeAll, WheelSize: " 700C "}
	if err := frame.Validate(); err != nil {
		t.Fatalf("validate frame: %v", err)
	}
	if frame.WheelSize != "700C" {
		t.Fatalf("normalized frame wheel size = %q, want %q", frame.WheelSize, "700C")
	}
	frame.WheelSize = strings.Repeat("x", 33)
	if err := frame.Validate(); err == nil {
		t.Fatal("expected frame wheel size longer than 32 bytes to be rejected")
	}

	fork := &ForkFitmentEntry{BrandName: "Trek", ModelName: "Madone", YearMode: YearModeAll, WheelSize: " 700C "}
	if err := fork.Validate(); err != nil {
		t.Fatalf("validate fork: %v", err)
	}
	if fork.WheelSize != "700C" {
		t.Fatalf("normalized fork wheel size = %q, want %q", fork.WheelSize, "700C")
	}
	fork.WheelSize = strings.Repeat("x", 33)
	if err := fork.Validate(); err == nil {
		t.Fatal("expected fork wheel size longer than 32 bytes to be rejected")
	}
}

func TestWheelSizeClaimSnapshotAndReviewRequireExplicitWheelSizeCheck(t *testing.T) {
	frame := &FrameFitmentEntry{
		BrandName: "Giant", ModelName: "Defy Advanced Pro 0", SeriesName: "Defy",
		GenerationName: "2026", YearMode: YearModeSingle, YearFrom: fitmentYearPointer(2026),
		MarketCode: "TW", WheelSize: "700C",
	}
	fork := &ForkFitmentEntry{
		BrandName: "Giant", ModelName: "Defy Advanced Pro 0", SeriesName: "Defy",
		GenerationName: "2026", YearMode: YearModeSingle, YearFrom: fitmentYearPointer(2026),
		MarketCode: "TW", WheelSize: "700C",
	}
	frameSnapshot := NewFrameFitmentClaimSnapshot(frame, "rear_ta_12x142")
	forkSnapshot := NewForkFitmentClaimSnapshot(fork, "front_ta_12x100")
	if frameSnapshot.WheelSize != "700C" || forkSnapshot.WheelSize != "700C" {
		t.Fatalf("frame/fork wheel-size snapshots = %q/%q, want 700C/700C", frameSnapshot.WheelSize, forkSnapshot.WheelSize)
	}

	evidence := AxleInterfaceStandardEvidenceFields{
		SourceType: EvidenceSourceManufacturerProductPage, PublisherName: "Giant",
		DocumentTitle: "Defy Advanced Pro 0 product page", SourceURL: "https://www.giant-bicycles.com/tw/defy-advanced-pro-0",
		ApplicabilityScope:    "The manufacturer lists the complete bicycle with 700x32c tires.",
		ApplicabilitySnapshot: frameSnapshot,
	}
	if err := evidence.ValidateForSubmission(); err != nil {
		t.Fatalf("validate manufacturer source: %v", err)
	}
	baseReviewedFields := append([]string(nil), RequiredEvidenceReviewedFields...)
	if err := evidence.ValidateVerification(baseReviewedFields); err == nil {
		t.Fatal("expected wheel-size claim to require explicit wheel-size review")
	}
	baseReviewedFields = append(baseReviewedFields, EvidenceReviewedWheelSize)
	if err := evidence.ValidateVerification(baseReviewedFields); err != nil {
		t.Fatalf("validate complete wheel-size review: %v", err)
	}

	unknownWheelSizeEvidence := evidence
	unknownWheelSizeEvidence.ApplicabilitySnapshot.WheelSize = ""
	if err := unknownWheelSizeEvidence.ValidateVerification(RequiredEvidenceReviewedFields); err != nil {
		t.Fatalf("wheel-size review must remain optional when the manufacturer fact is unknown: %v", err)
	}
}

func fitmentYearPointer(year int) *int {
	return &year
}
