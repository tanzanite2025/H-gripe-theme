package fitmentcatalog

import "testing"

func TestFitmentSourceEvidenceVerificationRequiresManufacturerSpecificSource(t *testing.T) {
	base := AxleInterfaceStandardEvidenceFields{
		SourceType:         EvidenceSourceFormalStandard,
		PublisherName:      "Standards body",
		DocumentTitle:      "Axle interface dimensions",
		SourceURL:          "https://example.test/standard.pdf",
		ApplicabilityScope: "The standard definition only.",
	}
	if err := base.ValidateVerification(RequiredEvidenceReviewedFields); err == nil {
		t.Fatal("formal standard must not verify a model-specific fitment claim")
	}

	base.SourceType = EvidenceSourceOther
	if err := base.ValidateVerification(RequiredEvidenceReviewedFields); err == nil {
		t.Fatal("other source types must not verify a model-specific fitment claim")
	}

	base.SourceType = EvidenceSourceManufacturerDocument
	if err := base.ValidateVerification(RequiredEvidenceReviewedFields); err != nil {
		t.Fatalf("manufacturer document should verify a complete model claim: %v", err)
	}
}
