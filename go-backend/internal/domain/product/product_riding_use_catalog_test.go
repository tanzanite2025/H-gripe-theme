package product

import (
	"reflect"
	"testing"
)

func TestProductRidingUseCatalogProvidesSharedLocalizedLabels(t *testing.T) {
	ridingUses := []string{"road", "gravel", "touring-bikepacking"}
	wantChinese := []string{"公路骑行", "Gravel 碎石骑行", "旅行 / Bikepacking"}
	wantEnglish := []string{"Road cycling", "Gravel cycling", "Touring / bikepacking"}

	if got := ProductRidingUseDisplayLabels(ridingUses, "zh_cn"); !reflect.DeepEqual(got, wantChinese) {
		t.Fatalf("Chinese riding use labels = %#v, want %#v", got, wantChinese)
	}
	if got := ProductRidingUseDisplayLabels(ridingUses, "en"); !reflect.DeepEqual(got, wantEnglish) {
		t.Fatalf("English riding use labels = %#v, want %#v", got, wantEnglish)
	}
}

func TestValidateProductRidingUsesRequiresRegisteredDistinctValues(t *testing.T) {
	if err := ValidateProductRidingUses([]string{"road", "gravel"}, true); err != nil {
		t.Fatalf("expected registered riding uses to be accepted: %v", err)
	}

	for _, ridingUses := range [][]string{nil, {}, {"not-registered"}, {"road", "road"}} {
		if err := ValidateProductRidingUses(ridingUses, true); err == nil {
			t.Fatalf("expected riding uses %#v to be rejected", ridingUses)
		}
	}
	if err := ValidateProductRidingUses(nil, false); err != nil {
		t.Fatalf("optional empty riding uses should be accepted when a caller explicitly allows them: %v", err)
	}
}
