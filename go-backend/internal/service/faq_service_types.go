package service

import "commerce-platform/internal/domain/faq"

type FAQAdminUpdateInput struct {
	Question          string
	Answer            string
	AnswerImageURL    string
	AnswerImageAlt    string
	AnswerImageWidth  int
	AnswerImageHeight int
	AnswerImageSet    bool
	PageID            string
	Locale            string
	Status            string
	Order             int
}

type FAQPageAdminInput struct {
	RoutePath string
	Domain    string
	Locale    string
	Title     string
	Subtitle  string
	Status    string
	SortOrder int
}

type FAQPageAdminView struct {
	faq.FAQPage
	FAQCount int64     `json:"faq_count"`
	FAQs     []faq.FAQ `json:"faqs,omitempty"`
}

type FAQPublicItem struct {
	ID                string   `json:"id"`
	Question          string   `json:"question"`
	Answer            string   `json:"answer"`
	AnswerImageURL    string   `json:"answerImageUrl,omitempty"`
	AnswerImageAlt    string   `json:"answerImageAlt,omitempty"`
	AnswerImageWidth  int      `json:"answerImageWidth,omitempty"`
	AnswerImageHeight int      `json:"answerImageHeight,omitempty"`
	Tags              []string `json:"tags"`
}

type FAQPublicPageData struct {
	PageID    string          `json:"pageId"`
	RoutePath string          `json:"routePath"`
	Title     string          `json:"title,omitempty"`
	Subtitle  string          `json:"subtitle,omitempty"`
	Items     []FAQPublicItem `json:"items"`
}
