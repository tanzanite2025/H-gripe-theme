package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strconv"
	"strings"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/partnership"
	"commerce-platform/internal/pkg/email"
	"commerce-platform/internal/repository"
)

type GlobalPartnershipInquiryEmailOutboxHandler struct {
	repository *repository.GlobalPartnershipInquiryRepository
	sender     email.EmailService
	recipients []string
}

func NewGlobalPartnershipInquiryEmailOutboxHandler(
	repo *repository.GlobalPartnershipInquiryRepository,
	sender email.EmailService,
	recipients []string,
) *GlobalPartnershipInquiryEmailOutboxHandler {
	return &GlobalPartnershipInquiryEmailOutboxHandler{
		repository: repo,
		sender:     sender,
		recipients: append([]string(nil), recipients...),
	}
}

func GlobalPartnershipInquiryEmailRecipientsFromEnvironment() []string {
	configuredRecipients := strings.TrimSpace(os.Getenv("PARTNERSHIP_INQUIRY_EMAIL_RECIPIENTS"))
	if configuredRecipients == "" {
		configuredRecipients = strings.TrimSpace(os.Getenv("SMTP_REPLY_TO"))
	}
	seen := make(map[string]struct{})
	recipients := make([]string, 0)
	for _, rawAddress := range strings.Split(configuredRecipients, ",") {
		address := strings.TrimSpace(rawAddress)
		parsed, err := mail.ParseAddress(address)
		if address == "" || err != nil || parsed.Address != address {
			continue
		}
		key := strings.ToLower(address)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		recipients = append(recipients, address)
	}
	return recipients
}

func (h *GlobalPartnershipInquiryEmailOutboxHandler) Handle(ctx context.Context, event outbox.Event) error {
	if h == nil || h.repository == nil || h.sender == nil {
		return errors.New("global partnership inquiry email delivery is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if event.EventType != partnership.EventTypeGlobalPartnershipInquiryEmailDeliveryRequested ||
		event.AggregateType != partnership.AggregateTypeGlobalPartnershipInquiry {
		return fmt.Errorf("unsupported global partnership inquiry event %q for aggregate %q", event.EventType, event.AggregateType)
	}
	var payload partnership.GlobalPartnershipInquiryEmailDeliveryPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("decode global partnership inquiry email event: %w", err)
	}
	if payload.InquiryID == 0 || event.AggregateID != strconv.FormatUint(uint64(payload.InquiryID), 10) || payload.RequestedAt.IsZero() {
		return errors.New("global partnership inquiry email event is incomplete")
	}
	if len(h.recipients) == 0 {
		return errors.New("no global partnership inquiry email recipients are configured")
	}
	inquiry, err := h.repository.FindGlobalPartnershipInquiryByID(ctx, payload.InquiryID)
	if err != nil {
		return fmt.Errorf("load submitted global partnership inquiry %d for email delivery: %w", payload.InquiryID, err)
	}
	return h.sender.SendEmail(
		h.recipients,
		globalPartnershipInquiryEmailSubject(inquiry.PartnershipType),
		formatGlobalPartnershipInquiryEmailBody(*inquiry),
	)
}

func globalPartnershipInquiryEmailSubject(partnershipType string) string {
	subjects := map[string]string{
		"oem-odm":           "OEM / ODM partnership enquiry",
		"dealer-builder":    "Dealer / wheel builder wholesale enquiry",
		"teams-ambassadors": "Team / cycling ambassador partnership enquiry",
	}
	return "Global partnership: " + subjects[partnershipType]
}

func formatGlobalPartnershipInquiryEmailBody(inquiry partnership.GlobalPartnershipInquiry) string {
	labels := globalPartnershipInquiryEmailLabels(inquiry.Locale)
	lines := []string{
		labels.title,
		fmt.Sprintf("%s: %s", labels.partnershipType, globalPartnershipInquiryTypeLabel(inquiry.PartnershipType, inquiry.Locale)),
		fmt.Sprintf("%s: %s", labels.businessType, globalPartnershipInquiryBusinessTypeLabel(inquiry.BusinessType, inquiry.Locale)),
		fmt.Sprintf("%s: %s", labels.organization, emptyGlobalPartnershipInquiryValue(inquiry.Organization, labels.notProvided)),
		fmt.Sprintf("%s: %s", labels.name, inquiry.ContactName),
		fmt.Sprintf("%s: %s", labels.email, inquiry.ContactEmail),
	}
	if inquiry.WhatsApp != "" {
		lines = append(lines, fmt.Sprintf("%s: %s", labels.whatsapp, inquiry.WhatsApp))
	}
	if inquiry.WeChat != "" {
		lines = append(lines, fmt.Sprintf("%s: %s", labels.wechat, inquiry.WeChat))
	}
	lines = append(lines, labels.message, inquiry.Message, "", "Inquiry ID: "+strconv.FormatUint(uint64(inquiry.ID), 10))
	return strings.Join(lines, "\n")
}

type globalPartnershipInquiryEmailLabelSet struct {
	title           string
	partnershipType string
	businessType    string
	organization    string
	name            string
	email           string
	whatsapp        string
	wechat          string
	message         string
	notProvided     string
}

func globalPartnershipInquiryEmailLabels(locale string) globalPartnershipInquiryEmailLabelSet {
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		return globalPartnershipInquiryEmailLabelSet{
			title:           "全球合作伙伴咨询",
			partnershipType: "合作方向",
			businessType:    "您的身份",
			organization:    "公司或组织",
			name:            "联系人",
			email:           "联系邮箱",
			whatsapp:        "WhatsApp",
			wechat:          "微信号 / 手机号",
			message:         "合作意向",
			notProvided:     "未填写",
		}
	}
	return globalPartnershipInquiryEmailLabelSet{
		title:           "Global partnership enquiry",
		partnershipType: "Partnership type",
		businessType:    "Business type",
		organization:    "Company or organization",
		name:            "Contact name",
		email:           "Contact email",
		whatsapp:        "WhatsApp",
		wechat:          "WeChat ID / phone",
		message:         "Project details",
		notProvided:     "Not provided",
	}
}

func globalPartnershipInquiryTypeLabel(value, locale string) string {
	labels := map[string][2]string{
		"oem-odm":           {"OEM / ODM 品牌代工", "OEM / ODM brand manufacturing"},
		"dealer-builder":    {"车店 / 编轮技师批发", "Bike shop / wheel builder wholesale"},
		"teams-ambassadors": {"车队 / 骑行大使合作", "Team / cycling ambassador partnership"},
	}
	return localizedGlobalPartnershipInquiryLabel(labels[value], locale)
}

func globalPartnershipInquiryBusinessTypeLabel(value, locale string) string {
	labels := map[string][2]string{
		"brand":         {"自行车品牌", "Bicycle brand"},
		"bike_shop":     {"车店 / 经销商", "Bike shop / dealer"},
		"wheel_builder": {"独立编轮技师", "Independent wheel builder"},
		"team":          {"车队 / 俱乐部", "Team / cycling club"},
		"rider":         {"个人车手", "Individual rider"},
		"other":         {"其他", "Other"},
	}
	return localizedGlobalPartnershipInquiryLabel(labels[value], locale)
}

func localizedGlobalPartnershipInquiryLabel(label [2]string, locale string) string {
	if strings.HasPrefix(strings.ToLower(locale), "zh") {
		return label[0]
	}
	return label[1]
}

func emptyGlobalPartnershipInquiryValue(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
