package refundcancellation

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	Group = "refund_cancellation"
	Key   = "refund_cancellation_policy"
)

var nonAnchorIDChars = regexp.MustCompile(`[^a-z0-9_-]+`)

type Image struct {
	URL     string `json:"url"`
	Alt     string `json:"alt"`
	Caption string `json:"caption,omitempty"`
}

type Section struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Body    string   `json:"body"`
	Bullets []string `json:"bullets,omitempty"`
	Image   *Image   `json:"image,omitempty"`
}

type Policy struct {
	Title        string    `json:"title"`
	Intro        string    `json:"intro"`
	Sections     []Section `json:"sections"`
	ContactLabel string    `json:"contact_label,omitempty"`
	ContactURL   string    `json:"contact_url,omitempty"`
	UpdatedAt    string    `json:"updated_at,omitempty"`
}

func DefaultPolicy() Policy {
	return Policy{
		Title: "Refund & Cancellation Policy",
		Intro: "How we handle cancellations, refunds, returns, and exchanges to keep your experience predictable and fair.",
		Sections: []Section{
			{
				ID:    "eligibility",
				Title: "Eligibility",
				Body:  "For stocked, non-custom items, we accept return requests within 30 days of delivery when the item is unused and in original packaging. Made-to-order and custom-configured items follow the cancellation rules in Special Orders.",
			},
			{
				ID:    "condition",
				Title: "Condition of Items",
				Body:  "Returned items must be unused, undamaged, and include all accessories/manuals. We reserve the right to refuse returns that do not meet these conditions.",
			},
			{
				ID:    "special-orders",
				Title: "Special Orders",
				Body:  "Non-stock or custom-configured products (special orders) are made to order. Cancellation may be requested before production or material cutting starts; after production begins, cancellation may be unavailable. If a post-production cancellation is approved, a 15%-20% custom handling fee may be deducted for committed materials and labor.",
			},
			{
				ID:    "high-value-signature",
				Title: "High-Value Delivery",
				Body:  "Orders totaling $750 USD or more require a direct signature at delivery. The signature requirement is part of our delivery and dispute-protection process.",
			},
			{
				ID:    "process",
				Title: "Process",
				Bullets: []string{
					"Contact our support team with your order number and issue details.",
					"We will provide return instructions and, if applicable, a return authorization.",
					"Ship the item using a trackable method; retain proof of shipment.",
				},
			},
			{
				ID:    "refund-timing",
				Title: "Refund Method & Timing",
				Body:  "Refunds are processed to the original payment method within 5-10 business days after we receive and inspect the returned item.",
			},
			{
				ID:    "shipping-costs",
				Title: "Shipping Costs",
				Body:  "Return shipping is the customer's responsibility unless the item is defective or incorrect. Original shipping fees are non-refundable unless required by law.",
			},
			{
				ID:    "restocking-fee",
				Title: "Restocking & Refurbishment",
				Body:  "If an eligible return requires refurbishment or is missing original packaging or accessories, a fee of up to 20% of the original purchase value, with a minimum of USD $100, may be deducted after review.",
			},
			{
				ID:    "other-costs",
				Title: "Other Costs",
				Body:  "Unless otherwise specified under the warranty policy, shipping fees, duties, taxes, and any additional charges are borne by the customer.",
			},
			{
				ID:    "exchanges",
				Title: "Exchanges",
				Body:  "For exchanges, please initiate a return first, then place a new order once the return is approved. This ensures availability and faster processing.",
			},
		},
		ContactLabel: "For refund, cancellation, or return questions, contact our support team through the contact page.",
		ContactURL:   "/company/contact",
		UpdatedAt:    time.Date(2026, time.September, 4, 0, 0, 0, 0, time.UTC).Format(time.RFC3339),
	}
}

func DefaultSimplifiedChinesePolicy() Policy {
	policy := DefaultPolicy()
	policy.Title = "退款与取消政策"
	policy.Intro = "我们将以清晰、公平的方式处理取消、退款、退货和换货，帮助您获得可预期的购物体验。"
	policy.Sections[0].Title = "退货资格"
	policy.Sections[0].Body = "对于有库存且非定制的商品，商品送达后 30 天内，如商品未使用且保留原包装，我们接受退货申请。按订单生产或按客户需求定制的商品，按照“特殊订单”中的取消规则处理。"
	policy.Sections[1].Title = "商品状态"
	policy.Sections[1].Body = "退回的商品必须未使用、未损坏，并附带所有配件和说明书。对于不符合这些条件的退货，我们保留拒绝处理的权利。"
	policy.Sections[2].Title = "特殊订单"
	policy.Sections[2].Body = "非库存商品或按客户需求配置的商品属于特殊订单，均按订单生产。您可以在生产开始或材料裁切前申请取消；生产开始后，可能无法取消。如果生产开始后获准取消，可能会扣除 15%–20% 的定制处理费，用于已投入的材料和人工成本。"
	policy.Sections[3].Title = "高价值订单配送"
	policy.Sections[3].Body = "总金额达到或超过 750 美元的订单，送达时需要收件人本人签收。此签收要求是我们的配送和争议处理流程的一部分。"
	policy.Sections[4].Title = "办理流程"
	policy.Sections[4].Bullets = []string{
		"联系客户支持团队，并提供订单号和问题详情。",
		"我们会提供退货说明，并在适用时提供退货授权。",
		"请使用可追踪的方式寄回商品，并保留寄件凭证。",
	}
	policy.Sections[5].Title = "退款方式与时间"
	policy.Sections[5].Body = "我们收到退回商品并完成检查后，会在 5–10 个工作日内将退款退回至原付款方式。"
	policy.Sections[6].Title = "运费"
	policy.Sections[6].Body = "除商品存在缺陷或发错商品外，退货运费由客户承担。除法律另有规定外，原始运费不予退还。"
	policy.Sections[7].Title = "重新入库与翻新费用"
	policy.Sections[7].Body = "如符合退货条件的商品需要翻新，或缺少原包装或配件，经审核后，可能从退款中扣除最高为原购买金额 20% 的费用，最低收费为 100 美元。"
	policy.Sections[8].Title = "其他费用"
	policy.Sections[8].Body = "除保修政策另有说明外，运费、关税、税费及其他附加费用均由客户承担。"
	policy.Sections[9].Title = "换货"
	policy.Sections[9].Body = "如需换货，请先提交退货申请，并在退货获批后重新下单。这样有助于确认库存并加快处理。"
	policy.ContactLabel = "如有退款、取消订单或退货相关问题，请通过联系页面与客户支持团队联系。"
	return policy
}

func Normalize(policy Policy) (Policy, error) {
	policy.Title = strings.TrimSpace(policy.Title)
	policy.Intro = strings.TrimSpace(policy.Intro)
	policy.ContactLabel = strings.TrimSpace(policy.ContactLabel)
	policy.ContactURL = strings.TrimSpace(policy.ContactURL)

	if policy.Title == "" {
		return Policy{}, errors.New("policy title is required")
	}
	if len(policy.Sections) > 50 {
		return Policy{}, errors.New("policy cannot contain more than 50 sections")
	}

	seenIDs := make(map[string]struct{}, len(policy.Sections))
	seenAnchorIDs := make(map[string]struct{}, len(policy.Sections))
	normalizedSections := make([]Section, 0, len(policy.Sections))
	for index, section := range policy.Sections {
		section.ID = strings.TrimSpace(section.ID)
		if section.ID == "" {
			section.ID = fmt.Sprintf("section-%d", index+1)
		}
		if _, exists := seenIDs[section.ID]; exists {
			return Policy{}, fmt.Errorf("section id %q is duplicated", section.ID)
		}
		seenIDs[section.ID] = struct{}{}
		anchorID := sectionAnchorID(section.ID, index)
		if _, exists := seenAnchorIDs[anchorID]; exists {
			return Policy{}, fmt.Errorf("section id %q produces a duplicated page anchor", section.ID)
		}
		seenAnchorIDs[anchorID] = struct{}{}

		section.Title = strings.TrimSpace(section.Title)
		section.Body = strings.TrimSpace(section.Body)
		section.Bullets = normalizeLines(section.Bullets)

		if section.Image != nil {
			image := &Image{
				URL:     strings.TrimSpace(section.Image.URL),
				Alt:     strings.TrimSpace(section.Image.Alt),
				Caption: strings.TrimSpace(section.Image.Caption),
			}
			if image.URL == "" {
				section.Image = nil
			} else {
				if err := validateMediaURL(image.URL); err != nil {
					return Policy{}, fmt.Errorf("section %q image: %w", section.ID, err)
				}
				section.Image = image
			}
		}

		if section.Title == "" {
			return Policy{}, fmt.Errorf("section %q title is required", section.ID)
		}
		if section.Body == "" && len(section.Bullets) == 0 && section.Image == nil {
			return Policy{}, fmt.Errorf("section %q must contain text, bullets, or an image", section.ID)
		}

		normalizedSections = append(normalizedSections, section)
	}
	policy.Sections = normalizedSections

	if policy.ContactURL != "" {
		if err := validateContactURL(policy.ContactURL); err != nil {
			return Policy{}, err
		}
	}

	return policy, nil
}

func normalizeAnchorID(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = nonAnchorIDChars.ReplaceAllString(normalized, "-")
	normalized = strings.Trim(normalized, "-")
	return normalized
}

func sectionAnchorID(value string, index int) string {
	normalized := normalizeAnchorID(value)
	if normalized == "" {
		normalized = "section-" + strconv.Itoa(index+1)
	}
	return "refund-cancellation-" + normalized
}

func normalizeLines(lines []string) []string {
	normalized := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			normalized = append(normalized, line)
		}
	}
	return normalized
}

func validateMediaURL(value string) error {
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return errors.New("image URL must be an absolute HTTP(S) URL or a first-party relative path")
	}
	if parsed.User != nil {
		return errors.New("image URL must not contain credentials")
	}
	return nil
}

func validateContactURL(value string) error {
	if (strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//")) || strings.HasPrefix(value, "mailto:") {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return errors.New("contact URL must be a relative path, mailto URL, or absolute HTTP(S) URL")
	}
	if parsed.User != nil {
		return errors.New("contact URL must not contain credentials")
	}
	return nil
}
