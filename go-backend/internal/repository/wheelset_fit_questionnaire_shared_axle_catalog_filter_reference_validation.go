package repository

import (
	"commerce-platform/internal/domain/wheelsetfit"
	"encoding/json"
	"errors"
	"fmt"
)

var ErrWheelsetFitAxleCatalogReferenceInvalid = errors.New("wheelset questionnaire axle catalog reference is invalid")

func (repository *WheelsetFitQuestionnaireRepository) ValidateQuestionnaireAxleCatalogReferences(version *wheelsetfit.Version) error {
	for _, question := range version.Questions {
		for _, option := range question.Options {
			if err := repository.validateQuestionOptionAxleCatalogReferences(option, option); err != nil {
				return err
			}
		}
	}
	return nil
}

func (repository *WheelsetFitQuestionnaireRepository) validateQuestionOptionAxleCatalogReferences(option, previous wheelsetfit.Option) error {
	var effects, previousEffects struct {
		SpecFilters map[string][]string `json:"spec_filters"`
	}
	if len(option.ProductFilterEffects) == 0 {
		return nil
	}
	if err := json.Unmarshal(option.ProductFilterEffects, &effects); err != nil {
		return fmt.Errorf("%w: malformed product filters", ErrWheelsetFitAxleCatalogReferenceInvalid)
	}
	_ = json.Unmarshal(previous.ProductFilterEffects, &previousEffects)
	products := NewProductRepository(repository.db)
	for _, position := range []string{"front", "rear"} {
		codes := effects.SpecFilters[position+"_axle"]
		if len(codes) == 0 {
			continue
		}
		if err := products.ValidateSalesVariantAxleInterfaceStandardCodes(codes, previousEffects.SpecFilters[position+"_axle"], position); err != nil {
			return fmt.Errorf("%w: %v", ErrWheelsetFitAxleCatalogReferenceInvalid, err)
		}
	}
	return nil
}
