package service

import (
	"commerce-platform/internal/domain/faq"
	"commerce-platform/internal/pkg/faqcontent"
	"fmt"
	"strings"
)

func (s *FAQService) GetPublicByID(id uint) (*faq.FAQ, error) {
	item, err := s.faqRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if item.Status != "published" {
		return nil, ErrFAQNotFound
	}
	if strings.TrimSpace(item.PageID) != "" {
		page, pageErr := s.faqRepo.FindPageByPageIDLocale(item.PageID, item.Locale)
		if pageErr != nil && !IsRecordNotFound(pageErr) {
			return nil, pageErr
		}
		if pageErr == nil && (page.Status != "active" || page.RouteStatus == FAQRouteStatusStale || page.RouteStatus == FAQRouteStatusMissing) {
			return nil, ErrFAQNotFound
		}
	}
	if sanitized, sanitizeErr := faqcontent.SanitizeAnswer(item.Answer); sanitizeErr == nil {
		item.Answer = sanitized
	}
	item.AnswerImageURL = canonicalPublicMediaURL(s.mediaURLResolver, item.AnswerImageURL)
	return item, nil
}

func (s *FAQService) IncrementPublicViewCount(id uint) error {
	if _, err := s.GetPublicByID(id); err != nil {
		return err
	}
	return s.faqRepo.IncrementViewCount(id)
}

func (s *FAQService) GetPublicPageData(pageID, locale string) (*FAQPublicPageData, error) {
	page, err := s.faqRepo.FindPageByPageIDLocale(pageID, normalizeLocale(locale))
	if err != nil {
		return nil, err
	}
	if page.Status != "active" {
		return nil, ErrFAQNotFound
	}
	if page.RouteStatus == FAQRouteStatusStale || page.RouteStatus == FAQRouteStatusMissing {
		return nil, ErrFAQNotFound
	}

	faqItems, err := s.faqRepo.ListForPage(page.Locale, page.PageID, "published")
	if err != nil {
		return nil, err
	}
	faqItems = sanitizeFAQSliceForPublic(faqItems, s.mediaURLResolver)

	publicItems := make([]FAQPublicItem, 0, len(faqItems))
	for _, item := range faqItems {
		publicItems = append(publicItems, FAQPublicItem{
			ID:                fmt.Sprintf("%d", item.ID),
			Question:          item.Question,
			Answer:            item.Answer,
			AnswerImageURL:    item.AnswerImageURL,
			AnswerImageAlt:    item.AnswerImageAlt,
			AnswerImageWidth:  item.AnswerImageWidth,
			AnswerImageHeight: item.AnswerImageHeight,
			Tags:              []string{},
		})
	}

	publicPage := &FAQPublicPageData{
		PageID:    page.PageID,
		RoutePath: page.RoutePath,
		Title:     page.Title,
		Subtitle:  page.Subtitle,
		Items:     publicItems,
	}
	return publicPage, nil
}

func (s *FAQService) GetPublicPageDataByRoutePath(routePath, locale string) (*FAQPublicPageData, error) {
	page, err := s.faqRepo.FindPageByRoutePathLocale(normalizeRoutePath(routePath), normalizeLocale(locale))
	if err != nil {
		return nil, err
	}
	return s.GetPublicPageData(page.PageID, page.Locale)
}

func (s *FAQService) ListPublicPageData(locale string) ([]FAQPublicPageData, error) {
	normalizedLocale := normalizeLocale(locale)
	pages, err := s.faqRepo.ListPages(normalizedLocale, false)
	if err != nil {
		return nil, err
	}

	currentPages := make([]faq.FAQPage, 0, len(pages))
	for _, page := range pages {
		if page.RouteStatus == FAQRouteStatusStale || page.RouteStatus == FAQRouteStatusMissing {
			continue
		}
		currentPages = append(currentPages, page)
	}

	faqs, err := s.faqRepo.ListPublishedFAQsForPublicCatalog(normalizedLocale)
	if err != nil {
		return nil, err
	}
	faqs = sanitizeFAQSliceForPublic(faqs, s.mediaURLResolver)

	faqsByPageID := make(map[string][]FAQPublicItem)
	for _, item := range faqs {
		faqsByPageID[item.PageID] = append(faqsByPageID[item.PageID], FAQPublicItem{
			ID:                fmt.Sprintf("%d", item.ID),
			Question:          item.Question,
			Answer:            item.Answer,
			AnswerImageURL:    item.AnswerImageURL,
			AnswerImageAlt:    item.AnswerImageAlt,
			AnswerImageWidth:  item.AnswerImageWidth,
			AnswerImageHeight: item.AnswerImageHeight,
			Tags:              []string{},
		})
	}

	result := make([]FAQPublicPageData, 0, len(currentPages))
	for _, page := range currentPages {
		items := faqsByPageID[page.PageID]
		if len(items) == 0 {
			continue
		}
		result = append(result, FAQPublicPageData{
			PageID:    page.PageID,
			RoutePath: page.RoutePath,
			Title:     page.Title,
			Subtitle:  page.Subtitle,
			Items:     items,
		})
	}

	return result, nil
}

func sanitizeFAQSliceForPublic(items []faq.FAQ, resolvers ...PublicMediaURLResolver) []faq.FAQ {
	var resolver PublicMediaURLResolver
	if len(resolvers) > 0 {
		resolver = resolvers[0]
	}
	for index := range items {
		if sanitized, err := faqcontent.SanitizeAnswer(items[index].Answer); err == nil {
			items[index].Answer = sanitized
		}
		items[index].AnswerImageURL = canonicalPublicMediaURL(resolver, items[index].AnswerImageURL)
	}
	return items
}
