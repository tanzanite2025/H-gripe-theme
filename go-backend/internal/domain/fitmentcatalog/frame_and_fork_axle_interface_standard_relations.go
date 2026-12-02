package fitmentcatalog

import "time"

type FrameAxleInterfaceStandard struct {
	FrameEntryID uint      `gorm:"primaryKey;autoIncrement:false" json:"frame_entry_id"`
	StandardID   uint      `gorm:"primaryKey;autoIncrement:false" json:"standard_id"`
	CreatedAt    time.Time `json:"created_at"`
}

func (FrameAxleInterfaceStandard) TableName() string {
	return "fitment_frame_axle_interface_standards"
}

type ForkAxleInterfaceStandard struct {
	ForkEntryID uint      `gorm:"primaryKey;autoIncrement:false" json:"fork_entry_id"`
	StandardID  uint      `gorm:"primaryKey;autoIncrement:false" json:"standard_id"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ForkAxleInterfaceStandard) TableName() string {
	return "fitment_fork_axle_interface_standards"
}
