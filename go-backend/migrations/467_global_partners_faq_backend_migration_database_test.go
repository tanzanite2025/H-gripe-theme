package migrations_test

import (
	"strings"
	"testing"
)

func TestGlobalPartnersFAQBackendMigrationSeedsEditableLocalizedAnswersAndPreservesAdminEdits(t *testing.T) {
	transaction := createIsolatedTireRimWidthSelectionFAQMigrationTransaction(t)
	_, err := transaction.ExecContext(t.Context(), `
		INSERT INTO faq_pages (page_id, route_path, locale, title, subtitle)
		VALUES
			('custom-global-partners-page', '/company/global-partners', 'en', 'Global Partnerships FAQ', 'Common questions about becoming a global partner'),
			('custom-global-partners-page', '/company/global-partners', 'zh_cn', 'Global Partnerships FAQ', 'Common questions about becoming a global partner');
		INSERT INTO faqs (page_id, locale, question, answer, "order", created_at, updated_at)
		VALUES
			('custom-global-partners-page', 'en', 'What are the criteria for becoming a distributor?', 'We look for partners with established distribution channels, technical service capabilities, and a commitment to brand building. A background in premium cycling components is preferred.', 110, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
			('custom-global-partners-page', 'en', 'Do you offer OEM/ODM services for global brands?', 'Yes, we provide comprehensive OEM/ODM solutions, including mold design, layup optimization, and private labeling for established bicycle brands.', 120, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
			('custom-global-partners-page', 'en', 'How do you handle global evaluations and logistics?', 'We have extensive experience in global logistics, including DDP shipping to key markets. We can also arrange sample evaluations for potential partners to verify our quality standards.', 130, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
			('custom-global-partners-page', 'en', 'Is regional exclusivity available?', 'Regional exclusivity is negotiable based on projected volume, market coverage, and a proven track record of sales performance.', 140, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
			('custom-global-partners-page', 'zh_cn', 'What are the criteria for becoming a distributor?', 'We look for partners with established distribution channels, technical service capabilities, and a commitment to brand building. A background in premium cycling components is preferred.', 110, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
			('custom-global-partners-page', 'zh_cn', 'Do you offer OEM/ODM services for global brands?', 'Yes, we provide comprehensive OEM/ODM solutions, including mold design, layup optimization, and private labeling for established bicycle brands.', 120, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
			('custom-global-partners-page', 'zh_cn', 'How do you handle global evaluations and logistics?', 'We have extensive experience in global logistics, including DDP shipping to key markets. We can also arrange sample evaluations for potential partners to verify our quality standards.', 130, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
			('custom-global-partners-page', 'zh_cn', 'Is regional exclusivity available?', 'Regional exclusivity is negotiable based on projected volume, market coverage, and a proven track record of sales performance.', 140, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day'),
			('another-page', 'en', 'Keep another page FAQ', 'Unrelated answer', 10, NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day');
	`)
	if err != nil {
		t.Fatal(err)
	}

	const upMigration = "467_move_company_global_partners_faq_to_backend.up.sql"
	for run := 0; run < 2; run++ {
		executeTireRimWidthSelectionFAQMigrationSQL(t, transaction, upMigration)
	}

	var itemCount int
	for _, locale := range []string{"en", "zh_cn"} {
		if err := transaction.QueryRowContext(t.Context(),
			"SELECT count(*) FROM faqs WHERE page_id = 'custom-global-partners-page' AND locale = $1", locale,
		).Scan(&itemCount); err != nil {
			t.Fatal(err)
		}
		if itemCount != 4 {
			t.Fatalf("expected four editable %s questions without duplicates, got %d", locale, itemCount)
		}
	}

	answerContentChecks := []struct {
		locale          string
		sortOrder       int
		requiredPhrases []string
	}{
		{"en", 110, []string{"Company, brand and project information may be requested", "does not automatically qualify", "or count toward the project MOQ"}},
		{"en", 120, []string{"2,000–5,000 pieces", "5–20 days", "48 hours", "exclude transit time"}},
		{"en", 130, []string{"clear purchasing plan", "quoted separately", "quantity or value agreed", "calculated separately based on destination"}},
		{"en", 140, []string{"DDP", "Some small items", "exceptions and related charges"}},
		{"zh_cn", 110, []string{"产品型号、定制范围", "项目报价中列明", "不自动构成", "不计入项目 MOQ"}},
		{"zh_cn", 120, []string{"2,000–5,000 件", "5–20 天", "48 小时", "不含运输时效"}},
		{"zh_cn", 130, []string{"明确采购计划", "标准型号样品和定制开发样品", "约定的数量或金额", "运费根据目的地"}},
		{"zh_cn", 140, []string{"DDP", "特定物流渠道", "选择物流时明确标注"}},
	}
	for _, check := range answerContentChecks {
		var answer string
		if err := transaction.QueryRowContext(t.Context(), `
			SELECT answer FROM faqs
			WHERE page_id = 'custom-global-partners-page' AND locale = $1 AND "order" = $2
		`, check.locale, check.sortOrder).Scan(&answer); err != nil {
			t.Fatal(err)
		}
		for _, phrase := range check.requiredPhrases {
			if !strings.Contains(answer, phrase) {
				t.Fatalf("%s FAQ at order %d is missing detailed answer text %q", check.locale, check.sortOrder, phrase)
			}
		}
	}

	var localizedTitle, localizedSubtitle string
	if err := transaction.QueryRowContext(t.Context(),
		"SELECT title, subtitle FROM faq_pages WHERE page_id = 'custom-global-partners-page' AND locale = 'zh_cn'",
	).Scan(&localizedTitle, &localizedSubtitle); err != nil {
		t.Fatal(err)
	}
	if localizedTitle != "合作伙伴常见问答" || localizedSubtitle != "关于合作评估、项目起订量、交期、样品和物流的常见问题" {
		t.Fatal("migration did not localize the default Chinese FAQ page metadata")
	}

	var englishQuestion, englishAnswer, chineseQuestion, chineseAnswer string
	if err := transaction.QueryRowContext(t.Context(), `
		SELECT question, answer FROM faqs
		WHERE page_id = 'custom-global-partners-page' AND locale = 'en' AND "order" = 110
	`).Scan(&englishQuestion, &englishAnswer); err != nil {
		t.Fatal(err)
	}
	if englishQuestion != "What is the minimum order quantity (MOQ) for OEM / ODM orders?" || englishAnswer == "We look for partners with established distribution channels, technical service capabilities, and a commitment to brand building. A background in premium cycling components is preferred." {
		t.Fatal("migration did not replace the original English seed FAQ")
	}
	if err := transaction.QueryRowContext(t.Context(), `
		SELECT question, answer FROM faqs
		WHERE page_id = 'custom-global-partners-page' AND locale = 'zh_cn' AND "order" = 130
	`).Scan(&chineseQuestion, &chineseAnswer); err != nil {
		t.Fatal(err)
	}
	if chineseQuestion != "如何申请样品，费用和寄送流程是什么？" || chineseAnswer == "" {
		t.Fatal("migration did not seed the editable Chinese sample answer")
	}

	_, err = transaction.ExecContext(t.Context(), `
		UPDATE faqs SET answer = 'Administrator-edited sample answer', updated_at = NOW() + INTERVAL '1 second'
		WHERE page_id = 'custom-global-partners-page' AND locale = 'zh_cn' AND "order" = 130;
		UPDATE faq_pages SET title = 'Administrator title'
		WHERE page_id = 'custom-global-partners-page' AND locale = 'zh_cn';
	`)
	if err != nil {
		t.Fatal(err)
	}
	executeTireRimWidthSelectionFAQMigrationSQL(t, transaction, upMigration)

	if err := transaction.QueryRowContext(t.Context(), `
		SELECT answer FROM faqs
		WHERE page_id = 'custom-global-partners-page' AND locale = 'zh_cn' AND "order" = 130
	`).Scan(&chineseAnswer); err != nil {
		t.Fatal(err)
	}
	if chineseAnswer != "Administrator-edited sample answer" {
		t.Fatal("rerunning migration overwrote an administrator-edited answer")
	}
	if err := transaction.QueryRowContext(t.Context(), `
		SELECT title FROM faq_pages
		WHERE page_id = 'custom-global-partners-page' AND locale = 'zh_cn'
	`).Scan(&localizedTitle); err != nil {
		t.Fatal(err)
	}
	if localizedTitle != "Administrator title" {
		t.Fatal("rerunning migration overwrote administrator FAQ page metadata")
	}

	executeTireRimWidthSelectionFAQMigrationSQL(t, transaction, "467_move_company_global_partners_faq_to_backend.down.sql")
	var restoredEnglishQuestion, restoredEnglishAnswer string
	if err := transaction.QueryRowContext(t.Context(), `
		SELECT question, answer FROM faqs
		WHERE page_id = 'custom-global-partners-page' AND locale = 'en' AND "order" = 110
	`).Scan(&restoredEnglishQuestion, &restoredEnglishAnswer); err != nil {
		t.Fatal(err)
	}
	if restoredEnglishQuestion != "What are the criteria for becoming a distributor?" || restoredEnglishAnswer != "We look for partners with established distribution channels, technical service capabilities, and a commitment to brand building. A background in premium cycling components is preferred." {
		t.Fatal("rollback did not restore the untouched English seed row")
	}
	if err := transaction.QueryRowContext(t.Context(), `
		SELECT count(*) FROM faqs
		WHERE page_id = 'custom-global-partners-page' AND locale = 'zh_cn'
	`).Scan(&itemCount); err != nil {
		t.Fatal(err)
	}
	if itemCount != 4 {
		t.Fatalf("rollback must restore the other Chinese defaults and preserve the edited sample, got %d", itemCount)
	}
	if err := transaction.QueryRowContext(t.Context(), `
		SELECT question, answer FROM faqs
		WHERE page_id = 'custom-global-partners-page' AND locale = 'zh_cn' AND "order" = 110
	`).Scan(&chineseQuestion, &chineseAnswer); err != nil {
		t.Fatal(err)
	}
	if chineseQuestion != "What are the criteria for becoming a distributor?" {
		t.Fatal("rollback did not restore the untouched Chinese legacy question")
	}
	if err := transaction.QueryRowContext(t.Context(), "SELECT count(*) FROM faqs WHERE page_id = 'another-page'").Scan(&itemCount); err != nil {
		t.Fatal(err)
	}
	if itemCount != 1 {
		t.Fatal("migration changed an unrelated page FAQ")
	}
}
