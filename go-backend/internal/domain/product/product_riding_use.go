package product

import "time"

type ProductRidingUse struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Code      string    `gorm:"type:varchar(80);uniqueIndex;not null" json:"code"`
	NameZh    string    `gorm:"type:varchar(120);not null" json:"name_zh"`
	NameEn    string    `gorm:"type:varchar(120);not null" json:"name_en"`
	IsEnabled bool      `gorm:"not null;default:true;index" json:"is_enabled"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ProductRidingUse) TableName() string {
	return "product_riding_uses"
}
