package service

import (
	"testing"

	faqdomain "commerce-platform/internal/domain/faq"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestFAQServicePublicAccessRequiresPublishedFAQ(t *testing.T) {
	db, faqService := newTestFAQService(t)

	publishedFAQ := faqdomain.FAQ{
		Question: "Published?",
		Answer:   "<p>Yes</p>",
		Status:   "published",
		Locale:   "en",
	}
	require.NoError(t, db.Create(&publishedFAQ).Error)

	draftFAQ := faqdomain.FAQ{
		Question: "Draft?",
		Answer:   "<p>No</p>",
		Status:   "draft",
		Locale:   "en",
	}
	require.NoError(t, db.Create(&draftFAQ).Error)

	_, err := faqService.GetPublicByID(draftFAQ.ID)
	require.ErrorIs(t, err, ErrFAQNotFound)

	err = faqService.IncrementPublicViewCount(draftFAQ.ID)
	require.ErrorIs(t, err, ErrFAQNotFound)

	require.NoError(t, faqService.IncrementPublicViewCount(publishedFAQ.ID))

	var refreshed faqdomain.FAQ
	require.NoError(t, db.First(&refreshed, publishedFAQ.ID).Error)
	assert.Equal(t, 1, refreshed.ViewCount)
}

func TestFAQServicePublicResponsesCanonicalizeAnswerImageURL(t *testing.T) {
	db, faqService := newTestFAQService(t)
	faqService.ConfigureMediaService(NewMediaService(nil, nil, nil, "https://shop.example.test", 20<<30))

	publishedFAQ := faqdomain.FAQ{
		Question:       "Image?",
		Answer:         "<p>Yes</p>",
		AnswerImageURL: "http://media.internal:8080/uploads/faq/answer.webp",
		Status:         "published",
		Locale:         "en",
	}
	require.NoError(t, db.Create(&publishedFAQ).Error)

	publicFAQ, err := faqService.GetPublicByID(publishedFAQ.ID)
	require.NoError(t, err)
	assert.Equal(t, "https://shop.example.test/uploads/faq/answer.webp", publicFAQ.AnswerImageURL)

	items, _, err := faqService.List("en", "", "published", 1, 20)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "https://shop.example.test/uploads/faq/answer.webp", items[0].AnswerImageURL)
}

func TestFAQServicePublicPageRejectsHiddenPage(t *testing.T) {
	db, faqService := newTestFAQService(t)

	hiddenPage := faqdomain.FAQPage{
		PageID:    "hidden-page",
		RoutePath: "/hidden",
		Locale:    "en",
		Title:     "Hidden",
		Status:    "hidden",
	}
	require.NoError(t, db.Create(&hiddenPage).Error)

	_, err := faqService.GetPublicPageData(hiddenPage.PageID, hiddenPage.Locale)
	require.ErrorIs(t, err, ErrFAQNotFound)
}

func TestFAQServicePublicEndpointsHideStaleFAQPages(t *testing.T) {
	db, faqService := newTestFAQService(t)

	stalePage := faqdomain.FAQPage{
		PageID:      "legacy-page",
		RoutePath:   "/legacy-page",
		RouteStatus: FAQRouteStatusStale,
		Locale:      "en",
		Title:       "Legacy",
		Status:      "active",
	}
	require.NoError(t, db.Create(&stalePage).Error)

	staleFAQ := faqdomain.FAQ{
		PageID:   stalePage.PageID,
		Question: "Legacy question",
		Answer:   "<p>Legacy answer</p>",
		Status:   "published",
		Locale:   "en",
	}
	require.NoError(t, db.Create(&staleFAQ).Error)

	_, err := faqService.GetPublicByID(staleFAQ.ID)
	require.ErrorIs(t, err, ErrFAQNotFound)

	items, total, err := faqService.List("en", "", "published", 1, 20)
	require.NoError(t, err)
	assert.Empty(t, items)
	assert.Zero(t, total)

	items, total, err = faqService.Search("Legacy", "en", 1, 20)
	require.NoError(t, err)
	assert.Empty(t, items)
	assert.Zero(t, total)

	items, err = faqService.GetPopular("en", 10)
	require.NoError(t, err)
	assert.Empty(t, items)
}

func TestFAQServiceListPublicPageDataBatchesPublishedFAQsForCurrentPages(t *testing.T) {
	db, faqService := newTestFAQService(t)

	pages := []faqdomain.FAQPage{
		{PageID: "first-page", RoutePath: "/first", RouteStatus: FAQRouteStatusCurrent, Locale: "en", Title: "First", SortOrder: 1, Status: "active"},
		{PageID: "second-page", RoutePath: "/second", RouteStatus: FAQRouteStatusCurrent, Locale: "en", Title: "Second", SortOrder: 2, Status: "active"},
		{PageID: "empty-page", RoutePath: "/empty", RouteStatus: FAQRouteStatusCurrent, Locale: "en", Title: "Empty", SortOrder: 3, Status: "active"},
		{PageID: "hidden-page", RoutePath: "/hidden", RouteStatus: FAQRouteStatusCurrent, Locale: "en", Title: "Hidden", SortOrder: 4, Status: "hidden"},
		{PageID: "stale-page", RoutePath: "/stale", RouteStatus: FAQRouteStatusStale, Locale: "en", Title: "Stale", SortOrder: 5, Status: "active"},
	}
	require.NoError(t, db.Create(&pages).Error)

	faqs := []faqdomain.FAQ{
		{PageID: "first-page", Locale: "en", Question: "Second question", Answer: "Second answer", Status: "published", Order: 2},
		{PageID: "first-page", Locale: "en", Question: "First question", Answer: "First answer", Status: "published", Order: 1},
		{PageID: "second-page", Locale: "en", Question: "Second page question", Answer: "Second page answer", Status: "published", Order: 1},
		{PageID: "hidden-page", Locale: "en", Question: "Hidden question", Answer: "Hidden answer", Status: "published", Order: 1},
		{PageID: "stale-page", Locale: "en", Question: "Stale question", Answer: "Stale answer", Status: "published", Order: 1},
		{PageID: "first-page", Locale: "en", Question: "Draft question", Answer: "Draft answer", Status: "draft", Order: 0},
		{PageID: "missing-page", Locale: "en", Question: "Unassigned question", Answer: "Unassigned answer", Status: "published", Order: 0},
		{PageID: "first-page", Locale: "de", Question: "German question", Answer: "German answer", Status: "published", Order: 0},
	}
	require.NoError(t, db.Create(&faqs).Error)

	result, err := faqService.ListPublicPageData("en")
	require.NoError(t, err)
	require.Len(t, result, 2)

	assert.Equal(t, "first-page", result[0].PageID)
	assert.Equal(t, []string{"First question", "Second question"}, []string{result[0].Items[0].Question, result[0].Items[1].Question})
	assert.Equal(t, "second-page", result[1].PageID)
	assert.Equal(t, "Second page question", result[1].Items[0].Question)
}

func newTestFAQService(t *testing.T) (*gorm.DB, *FAQService) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	require.NoError(t, db.AutoMigrate(
		&faqdomain.FAQ{},
		&faqdomain.FAQPage{},
	))

	return db, NewFAQService(repository.NewFAQRepository(db))
}
