package partnership

import "time"

const (
	EventTypeGlobalPartnershipInquiryEmailDeliveryRequested = "global_partnership_inquiry.email_delivery_requested"
	AggregateTypeGlobalPartnershipInquiry                   = "global_partnership_inquiry"
)

type GlobalPartnershipInquiry struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	IdempotencyKey  string    `gorm:"size:100;not null;uniqueIndex" json:"-"`
	PayloadHash     string    `gorm:"size:64;not null" json:"-"`
	PartnershipType string    `gorm:"size:40;not null;index" json:"partnership_type"`
	BusinessType    string    `gorm:"size:40;not null" json:"business_type"`
	Organization    string    `gorm:"size:200;not null;default:''" json:"organization"`
	ContactName     string    `gorm:"size:100;not null" json:"name"`
	ContactEmail    string    `gorm:"size:254;not null" json:"email"`
	WhatsApp        string    `gorm:"size:100;not null;default:''" json:"whatsapp"`
	WeChat          string    `gorm:"size:100;not null;default:''" json:"wechat"`
	Message         string    `gorm:"type:text;not null" json:"message"`
	Locale          string    `gorm:"size:20;not null;default:'en'" json:"locale"`
	CreatedAt       time.Time `gorm:"not null;index" json:"created_at"`
	UpdatedAt       time.Time `gorm:"not null" json:"updated_at"`
}

func (GlobalPartnershipInquiry) TableName() string {
	return "global_partnership_inquiries"
}

type GlobalPartnershipInquiryEmailDeliveryPayload struct {
	InquiryID   uint      `json:"inquiry_id"`
	RequestedAt time.Time `json:"requested_at"`
}

type GlobalPartnershipInquiryEmailDeliveryStatus struct {
	Status    string `json:"email_delivery_status"`
	Attempts  int    `json:"email_delivery_attempts"`
	LastError string `json:"email_delivery_error,omitempty"`
}

type GlobalPartnershipInquirySummary struct {
	ID              uint      `json:"id"`
	PartnershipType string    `json:"partnership_type"`
	BusinessType    string    `json:"business_type"`
	Organization    string    `json:"organization"`
	ContactName     string    `json:"name"`
	ContactEmail    string    `json:"email"`
	CreatedAt       time.Time `json:"created_at"`
}

type GlobalPartnershipInquiryListItem struct {
	Inquiry GlobalPartnershipInquirySummary             `json:"inquiry"`
	Email   GlobalPartnershipInquiryEmailDeliveryStatus `json:"email"`
}
