package product

import (
	"time"

	"commerce-platform/internal/domain/currency"
	domainmoney "commerce-platform/internal/domain/money"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ProductVariant struct {
	ManufacturerProductIdentifier string                                       `gorm:"size:70;not null;default:''" json:"manufacturer_product_identifier"`
	StandardProductIdentifier     string                                       `gorm:"size:70;not null;default:''" json:"standard_product_identifier"`
	AxleInterfaceStandards        []SalesVariantAxleInterfaceStandardReference `gorm:"-" json:"axle_interface_standards,omitempty"`
	WheelsetVariantSpecification  *WheelsetVariantSpecification                `gorm:"serializer:json;type:jsonb" json:"wheelset_variant_specification,omitempty"`
	CarbonRimSpecification        *CarbonRimVariantSpecification               `gorm:"serializer:json;type:jsonb" json:"carbon_rim_specification,omitempty"`
	HubVariantSpecification       *HubVariantSpecification                     `gorm:"serializer:json;type:jsonb" json:"hub_variant_specification,omitempty"`
	ID                            uint                                         `gorm:"primarykey" json:"id"`
	ProductID                     uint                                         `gorm:"not null;index" json:"product_id"`
	MasterVariantID               *uint                                        `gorm:"index" json:"master_variant_id,omitempty"`
	ShippingTemplateIDs           []uint                                       `gorm:"-" json:"shipping_template_ids"`
	ShippingTemplateBindings      []ProductShippingTemplateBinding             `gorm:"foreignKey:VariantID;references:ID" json:"shipping_template_bindings,omitempty"`
	SKU                           string                                       `gorm:"type:varchar(120);uniqueIndex:idx_product_variants_sku_active,where:deleted_at IS NULL;not null" json:"sku"`
	Title                         string                                       `gorm:"type:varchar(160)" json:"title"`
	OptionValues                  string                                       `gorm:"type:jsonb;not null;default:'{}'" json:"-"`
	Currency                      string                                       `gorm:"size:3;not null;default:'USD';index" json:"currency"`
	PriceMinor                    int64                                        `gorm:"column:price_minor;not null;default:0" json:"price_minor"`
	// DisplayPriceData is hydrated from ProductDisplayPriceSnapshot by the
	// repository read model loader. It is intentionally not persisted on the
	// transactional product_variants table.
	DisplayPriceData     datatypes.JSON                  `gorm:"-" json:"-"`
	DisplayPriceSnapshot *ProductDisplayPriceSnapshot    `gorm:"-" json:"-"`
	Stock                int                             `gorm:"default:0;not null" json:"stock"`
	Weight               int                             `gorm:"column:weight_grams" json:"weight_grams"`
	IsDefault            bool                            `gorm:"default:false;not null" json:"is_default"`
	IsActive             bool                            `gorm:"default:true;not null" json:"is_active"`
	SortOrder            int                             `gorm:"default:0;not null" json:"sort_order"`
	CreatedAt            time.Time                       `json:"created_at"`
	UpdatedAt            time.Time                       `json:"updated_at"`
	DeletedAt            gorm.DeletedAt                  `gorm:"index" json:"-"`
	OptionGroupRules     []ProductOptionGroupVariantRule `gorm:"foreignKey:VariantID" json:"-"`
	OptionValueRules     []ProductOptionValueVariantRule `gorm:"foreignKey:VariantID" json:"-"`
}

func (ProductVariant) TableName() string {
	return "product_variants"
}

func (v *ProductVariant) PriceMoney() (domainmoney.Money, error) {
	return domainmoney.New(v.PriceMinor, v.Currency)
}

func (v *ProductVariant) BeforeCreate(tx *gorm.DB) error {
	if v.OptionValues == "" {
		v.OptionValues = "{}"
	}
	return v.normalizeCurrency()
}

func (v *ProductVariant) BeforeSave(tx *gorm.DB) error {
	return v.normalizeCurrency()
}

// AfterFind exposes the inventory owned by the master variant while retaining
// the translated row's identity, SKU, price, and option metadata.
func (v *ProductVariant) AfterFind(tx *gorm.DB) error {
	if v.MasterVariantID == nil || *v.MasterVariantID == 0 {
		return nil
	}
	var master struct {
		ManufacturerProductIdentifier string
		StandardProductIdentifier     string
		WheelsetVariantSpecification  *WheelsetVariantSpecification `gorm:"serializer:json;type:jsonb"`
		Stock                         int
		CarbonRimSpecification        *CarbonRimVariantSpecification `gorm:"serializer:json;type:jsonb"`
		HubVariantSpecification       *HubVariantSpecification       `gorm:"serializer:json;type:jsonb"`
	}
	columns := []string{"stock"}
	if v.WheelsetVariantSpecification != nil {
		columns = append(columns, "wheelset_variant_specification")
	}
	if v.CarbonRimSpecification != nil {
		columns = append(columns, "carbon_rim_specification")
	}
	if v.HubVariantSpecification != nil {
		columns = append(columns, "hub_variant_specification")
		columns = append(columns, "manufacturer_product_identifier", "standard_product_identifier")
	}
	if err := tx.Model(&ProductVariant{}).Select(columns).Where("id = ?", *v.MasterVariantID).First(&master).Error; err != nil {
		return err
	}
	v.Stock = master.Stock
	if v.WheelsetVariantSpecification != nil {
		v.WheelsetVariantSpecification = master.WheelsetVariantSpecification
	}
	if v.CarbonRimSpecification != nil {
		v.CarbonRimSpecification = master.CarbonRimSpecification
	}
	if v.HubVariantSpecification != nil {
		v.HubVariantSpecification = master.HubVariantSpecification
		v.ManufacturerProductIdentifier = master.ManufacturerProductIdentifier
		v.StandardProductIdentifier = master.StandardProductIdentifier
	}
	return nil
}

func (v *ProductVariant) normalizeCurrency() error {
	v.Currency = currency.NormalizeCode(v.Currency)
	if v.Currency == "" {
		v.Currency = DefaultPriceCurrency
	}
	if !currency.IsValidCode(v.Currency) || !currency.IsCatalogCode(v.Currency) {
		return gorm.ErrInvalidData
	}
	if v.PriceMinor < 0 {
		return gorm.ErrInvalidData
	}
	return nil
}
