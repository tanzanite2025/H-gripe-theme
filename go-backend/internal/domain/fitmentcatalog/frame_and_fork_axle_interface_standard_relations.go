package fitmentcatalog

import "time"

type FrameAxleInterfaceStandard struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	FrameEntryID uint      `gorm:"not null;uniqueIndex:uk_fitment_frame_axle_interface_standard" json:"frame_entry_id"`
	StandardID   uint      `gorm:"not null;uniqueIndex:uk_fitment_frame_axle_interface_standard" json:"standard_id"`
	IsActive     bool      `gorm:"not null;default:true;index" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (FrameAxleInterfaceStandard) TableName() string {
	return "fitment_frame_axle_interface_standards"
}

type ForkAxleInterfaceStandard struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ForkEntryID uint      `gorm:"not null;uniqueIndex:uk_fitment_fork_axle_interface_standard" json:"fork_entry_id"`
	StandardID  uint      `gorm:"not null;uniqueIndex:uk_fitment_fork_axle_interface_standard" json:"standard_id"`
	IsActive    bool      `gorm:"not null;default:true;index" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (ForkAxleInterfaceStandard) TableName() string {
	return "fitment_fork_axle_interface_standards"
}
