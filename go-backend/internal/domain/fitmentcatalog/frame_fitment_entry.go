package fitmentcatalog

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"commerce-platform/internal/domain/axleinterfacecatalog"
)

type YearMode string

const (
	YearModeSingle  YearMode = "single"
	YearModeRange   YearMode = "range"
	YearModeAll     YearMode = "all"
	YearModeUnknown YearMode = "unknown"
)

type FrameFitmentEntry struct {
	ID             uint           `gorm:"primarykey" json:"id"`
	BrandName      string         `gorm:"size:160;not null" json:"brand_name"`
	ModelName      string         `gorm:"size:160;not null" json:"model_name"`
	SeriesName     string         `gorm:"size:160" json:"series_name"`
	GenerationName string         `gorm:"size:160" json:"generation_name"`
	YearMode       YearMode       `gorm:"size:16;not null;default:'unknown'" json:"year_mode"`
	YearFrom       *int           `json:"year_from"`
	YearTo         *int           `json:"year_to"`
	MarketCode     string         `gorm:"size:32" json:"market_code"`
	WheelSize      string         `gorm:"size:32;not null;default:''" json:"wheel_size"`
	Notes          string         `gorm:"type:text" json:"notes"`
	IsEnabled      bool           `gorm:"not null;default:false;index" json:"is_enabled"`
	SortOrder      int            `gorm:"not null;default:0;index" json:"sort_order"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	AxleInterfaceStandards     []axleinterfacecatalog.BicycleAxleInterfaceStandard `gorm:"-" json:"axle_interface_standards"`
	AxleInterfaceStandardCount int                                                 `gorm:"-" json:"axle_interface_standard_count"`
}

func (FrameFitmentEntry) TableName() string {
	return "fitment_frame_entries"
}

func (entry *FrameFitmentEntry) BeforeCreate(tx *gorm.DB) error {
	return entry.Normalize()
}

func (entry *FrameFitmentEntry) BeforeSave(tx *gorm.DB) error {
	return entry.Normalize()
}

func (entry *FrameFitmentEntry) Normalize() error {
	if entry == nil {
		return fmt.Errorf("frame fitment entry is nil")
	}

	entry.BrandName = strings.TrimSpace(entry.BrandName)
	entry.ModelName = strings.TrimSpace(entry.ModelName)
	entry.SeriesName = strings.TrimSpace(entry.SeriesName)
	entry.GenerationName = strings.TrimSpace(entry.GenerationName)
	entry.MarketCode = strings.ToUpper(strings.TrimSpace(entry.MarketCode))
	entry.WheelSize = strings.TrimSpace(entry.WheelSize)
	entry.Notes = strings.TrimSpace(entry.Notes)

	if entry.YearMode == "" {
		entry.YearMode = YearModeUnknown
	}

	return nil
}

func (entry *FrameFitmentEntry) Validate() error {
	if entry == nil {
		return fmt.Errorf("frame fitment entry is nil")
	}
	if err := entry.Normalize(); err != nil {
		return err
	}
	if entry.BrandName == "" {
		return fmt.Errorf("brand_name is required")
	}
	if entry.ModelName == "" {
		return fmt.Errorf("model_name is required")
	}
	if len(entry.BrandName) > 160 {
		return fmt.Errorf("brand_name is too long")
	}
	if len(entry.ModelName) > 160 {
		return fmt.Errorf("model_name is too long")
	}
	if len(entry.SeriesName) > 160 {
		return fmt.Errorf("series_name is too long")
	}
	if len(entry.GenerationName) > 160 {
		return fmt.Errorf("generation_name is too long")
	}
	if len(entry.MarketCode) > 32 {
		return fmt.Errorf("market_code is too long")
	}
	if len(entry.WheelSize) > 32 {
		return fmt.Errorf("wheel_size is too long")
	}
	if entry.SortOrder < 0 {
		return fmt.Errorf("sort_order must be non-negative")
	}

	switch entry.YearMode {
	case YearModeSingle:
		if entry.YearFrom == nil || entry.YearTo != nil {
			return fmt.Errorf("single year mode requires year_from and forbids year_to")
		}
		if err := validateYear(*entry.YearFrom); err != nil {
			return err
		}
	case YearModeRange:
		if entry.YearFrom == nil || entry.YearTo == nil {
			return fmt.Errorf("range year mode requires year_from and year_to")
		}
		if err := validateYear(*entry.YearFrom); err != nil {
			return err
		}
		if err := validateYear(*entry.YearTo); err != nil {
			return err
		}
		if *entry.YearFrom > *entry.YearTo {
			return fmt.Errorf("year_from must not be greater than year_to")
		}
	case YearModeAll, YearModeUnknown:
		if entry.YearFrom != nil || entry.YearTo != nil {
			return fmt.Errorf("%s year mode forbids year_from and year_to", entry.YearMode)
		}
	default:
		return fmt.Errorf("unsupported year_mode %q", entry.YearMode)
	}

	return nil
}

func validateYear(year int) error {
	if year < 1800 || year > 2200 {
		return fmt.Errorf("year must be between 1800 and 2200")
	}
	return nil
}
