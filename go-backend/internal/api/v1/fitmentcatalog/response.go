package fitmentcatalog

import (
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
	"commerce-platform/internal/service"
)

type paginationResponse struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type bicycleWheelsetOptionResponse struct {
	Frame                 frameEntryResponse                          `json:"frame"`
	Fork                  forkEntryResponse                           `json:"fork"`
	SelectionStatus       service.BicycleModelWheelsetSelectionStatus `json:"selection_status"`
	UnavailabilityReasons []string                                    `json:"unavailability_reasons"`
	WheelsetProductQuery  *wheelsetProductQueryResponse               `json:"wheelset_product_query,omitempty"`
}

type bicycleWheelsetBrandGroupResponse struct {
	BrandName string                          `json:"brand_name"`
	Options   []bicycleWheelsetOptionResponse `json:"options"`
}

type wheelsetProductQueryResponse struct {
	CategorySlug string              `json:"category_slug"`
	SpecFilters  map[string][]string `json:"spec_filters"`
}

type axleInterfaceStandardResponse struct {
	ID                         uint                                 `json:"id"`
	StandardCode               string                               `json:"standard_code"`
	DisplayName                string                               `json:"display_name"`
	Position                   axleinterfacecatalog.Position        `json:"position"`
	AxleType                   axleinterfacecatalog.AxleType        `json:"axle_type"`
	HubOverLocknutDimensionMM  int                                  `json:"hub_over_locknut_dimension_mm"`
	DropoutInterfaceDiameterMM *float64                             `json:"dropout_interface_diameter_mm"`
	InterfaceVariant           string                               `json:"interface_variant"`
	LifecycleStatus            axleinterfacecatalog.LifecycleStatus `json:"lifecycle_status"`
}

type frameEntryResponse struct {
	ID                         uint                            `json:"id"`
	BrandName                  string                          `json:"brand_name"`
	ModelName                  string                          `json:"model_name"`
	SeriesName                 string                          `json:"series_name"`
	GenerationName             string                          `json:"generation_name"`
	YearMode                   fitmentcatalogdomain.YearMode   `json:"year_mode"`
	YearFrom                   *int                            `json:"year_from"`
	YearTo                     *int                            `json:"year_to"`
	MarketCode                 string                          `json:"market_code"`
	WheelSize                  string                          `json:"wheel_size"`
	Notes                      string                          `json:"notes"`
	CreatedAt                  time.Time                       `json:"created_at"`
	UpdatedAt                  time.Time                       `json:"updated_at"`
	LatestCurrentVerifiedAt    *time.Time                      `json:"latest_current_verified_at"`
	AxleInterfaceStandards     []axleInterfaceStandardResponse `json:"axle_interface_standards"`
	AxleInterfaceStandardCount int                             `json:"axle_interface_standard_count"`
}

type forkEntryResponse struct {
	ID                         uint                            `json:"id"`
	BrandName                  string                          `json:"brand_name"`
	ModelName                  string                          `json:"model_name"`
	SeriesName                 string                          `json:"series_name"`
	GenerationName             string                          `json:"generation_name"`
	YearMode                   fitmentcatalogdomain.YearMode   `json:"year_mode"`
	YearFrom                   *int                            `json:"year_from"`
	YearTo                     *int                            `json:"year_to"`
	MarketCode                 string                          `json:"market_code"`
	WheelSize                  string                          `json:"wheel_size"`
	Notes                      string                          `json:"notes"`
	CreatedAt                  time.Time                       `json:"created_at"`
	UpdatedAt                  time.Time                       `json:"updated_at"`
	LatestCurrentVerifiedAt    *time.Time                      `json:"latest_current_verified_at"`
	AxleInterfaceStandards     []axleInterfaceStandardResponse `json:"axle_interface_standards"`
	AxleInterfaceStandardCount int                             `json:"axle_interface_standard_count"`
}

func newPaginationResponse(page, pageSize int, total int64) paginationResponse {
	return paginationResponse{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: (int(total) + pageSize - 1) / pageSize,
	}
}

func newFrameEntryResponse(entry *fitmentcatalogdomain.FrameFitmentEntry, latestCurrentVerifiedAt *time.Time) frameEntryResponse {
	if entry == nil {
		return frameEntryResponse{AxleInterfaceStandards: []axleInterfaceStandardResponse{}}
	}
	standards := newUsableAxleInterfaceStandardResponses(entry.AxleInterfaceStandards)
	return frameEntryResponse{
		ID:                         entry.ID,
		BrandName:                  entry.BrandName,
		ModelName:                  entry.ModelName,
		SeriesName:                 entry.SeriesName,
		GenerationName:             entry.GenerationName,
		YearMode:                   entry.YearMode,
		YearFrom:                   entry.YearFrom,
		YearTo:                     entry.YearTo,
		MarketCode:                 entry.MarketCode,
		WheelSize:                  entry.WheelSize,
		Notes:                      entry.Notes,
		CreatedAt:                  entry.CreatedAt,
		UpdatedAt:                  entry.UpdatedAt,
		LatestCurrentVerifiedAt:    latestCurrentVerifiedAt,
		AxleInterfaceStandards:     standards,
		AxleInterfaceStandardCount: len(standards),
	}
}

func newForkEntryResponse(entry *fitmentcatalogdomain.ForkFitmentEntry, latestCurrentVerifiedAt *time.Time) forkEntryResponse {
	if entry == nil {
		return forkEntryResponse{AxleInterfaceStandards: []axleInterfaceStandardResponse{}}
	}
	standards := newUsableAxleInterfaceStandardResponses(entry.AxleInterfaceStandards)
	return forkEntryResponse{
		ID:                         entry.ID,
		BrandName:                  entry.BrandName,
		ModelName:                  entry.ModelName,
		SeriesName:                 entry.SeriesName,
		GenerationName:             entry.GenerationName,
		YearMode:                   entry.YearMode,
		YearFrom:                   entry.YearFrom,
		YearTo:                     entry.YearTo,
		MarketCode:                 entry.MarketCode,
		WheelSize:                  entry.WheelSize,
		Notes:                      entry.Notes,
		CreatedAt:                  entry.CreatedAt,
		UpdatedAt:                  entry.UpdatedAt,
		LatestCurrentVerifiedAt:    latestCurrentVerifiedAt,
		AxleInterfaceStandards:     standards,
		AxleInterfaceStandardCount: len(standards),
	}
}

func newUsableAxleInterfaceStandardResponses(
	standards []axleinterfacecatalog.BicycleAxleInterfaceStandard,
) []axleInterfaceStandardResponse {
	responses := make([]axleInterfaceStandardResponse, 0, len(standards))
	for _, standard := range standards {
		if standard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive &&
			standard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusRetired {
			continue
		}
		responses = append(responses, axleInterfaceStandardResponse{
			ID:                         standard.ID,
			StandardCode:               standard.StandardCode,
			DisplayName:                standard.DisplayName,
			Position:                   standard.Position,
			AxleType:                   standard.AxleType,
			HubOverLocknutDimensionMM:  standard.HubOverLocknutDimensionMM,
			DropoutInterfaceDiameterMM: standard.DropoutInterfaceDiameterMM,
			InterfaceVariant:           standard.InterfaceVariant,
			LifecycleStatus:            standard.LifecycleStatus,
		})
	}
	return responses
}
