package migrations_test

import (
	"context"
	"database/sql"
	"net"
	"net/url"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func TestWheelsetPrimaryRidingUseMigrationReplacesPublishedQuestionAndRollsBack(t *testing.T) {
	tx := createWheelsetQuestionnaireMigrationTransaction(t)
	seedWheelsetQuestionnaireMigrationFixture(t, tx)
	seedWheelsetQuestionnaireMigrationArchivedUnpublishedVersion(t, tx)
	seedWheelsetQuestionnaireMigrationSharedKeyReferences(t, tx)
	upMigration := readMigrationFile(t, "452_replace_legacy_riding_category_with_primary_riding_use.up.sql")
	downMigration := readMigrationFile(t, "452_replace_legacy_riding_category_with_primary_riding_use.down.sql")

	if _, err := tx.ExecContext(t.Context(), upMigration); err != nil {
		t.Fatalf("apply riding-use questionnaire migration: %v", err)
	}

	var archivedOldVersion, publishedNewVersion bool
	if err := tx.QueryRowContext(t.Context(), `
SELECT
    (SELECT status = 'archived' FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 1),
    (SELECT status = 'published' FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 3)
`).Scan(&archivedOldVersion, &publishedNewVersion); err != nil {
		t.Fatal(err)
	}
	if !archivedOldVersion || !publishedNewVersion {
		t.Fatalf("migration did not preserve history and publish replacement: old_archived=%t new_published=%t", archivedOldVersion, publishedNewVersion)
	}

	var firstQuestionKey string
	var retainedWheelSize bool
	if err := tx.QueryRowContext(t.Context(), `
SELECT
    (SELECT question_key FROM wheelset_fit_questions
     WHERE questionnaire_version_id = (SELECT id FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 3)
     ORDER BY sort_order, id LIMIT 1),
    EXISTS (
        SELECT 1 FROM wheelset_fit_questions
        WHERE questionnaire_version_id = (SELECT id FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 3)
          AND question_key = 'wheel_size'
    )
`).Scan(&firstQuestionKey, &retainedWheelSize); err != nil {
		t.Fatal(err)
	}
	if firstQuestionKey != "primary_riding_use" || !retainedWheelSize {
		t.Fatalf("replacement order/content is wrong: first=%q retained_wheel_size=%t", firstQuestionKey, retainedWheelSize)
	}

	var optionCount int
	var unknownUseValue string
	var unknownUseMarked bool
	var missingUseDescriptions int
	var missingWheelSizeDescriptions int
	if err := tx.QueryRowContext(t.Context(), `
SELECT COUNT(*)
FROM wheelset_fit_question_options option
JOIN wheelset_fit_questions question ON question.id = option.question_id
WHERE question.questionnaire_version_id = (SELECT id FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 3)
  AND question.question_key = 'primary_riding_use'
`).Scan(&optionCount); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRowContext(t.Context(), `
SELECT option.answer_value, option.is_unknown
FROM wheelset_fit_question_options option
JOIN wheelset_fit_questions question ON question.id = option.question_id
WHERE question.questionnaire_version_id = (SELECT id FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 3)
  AND question.question_key = 'primary_riding_use'
  AND option.option_key = 'unknown'
`).Scan(&unknownUseValue, &unknownUseMarked); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRowContext(t.Context(), `
SELECT COUNT(*)
FROM wheelset_fit_question_options option
JOIN wheelset_fit_questions question ON question.id = option.question_id
JOIN wheelset_fit_question_option_translations translation ON translation.option_id = option.id
WHERE question.questionnaire_version_id = (SELECT id FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 3)
  AND question.question_key = 'primary_riding_use'
  AND BTRIM(translation.description) = ''
`).Scan(&missingUseDescriptions); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRowContext(t.Context(), `
SELECT COUNT(*)
FROM wheelset_fit_question_options option
JOIN wheelset_fit_questions question ON question.id = option.question_id
JOIN wheelset_fit_question_option_translations translation ON translation.option_id = option.id
WHERE question.questionnaire_version_id = (SELECT id FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 3)
  AND question.question_key = 'wheel_size'
  AND option.answer_value IN ('20', '26', '27.5', '29', '700c')
  AND BTRIM(translation.description) = ''
`).Scan(&missingWheelSizeDescriptions); err != nil {
		t.Fatal(err)
	}
	if optionCount != 11 || unknownUseValue != "unknown" || !unknownUseMarked || missingUseDescriptions != 0 || missingWheelSizeDescriptions != 0 {
		t.Fatalf("question descriptions are incomplete: uses=%d unknown=%q marked=%t empty_use_descriptions=%d empty_wheel_size_descriptions=%d", optionCount, unknownUseValue, unknownUseMarked, missingUseDescriptions, missingWheelSizeDescriptions)
	}
	assertWheelsetQuestionnaireMigrationSharedKeyState(t, tx)

	expectWheelsetQuestionnaireMigrationRejection(t, tx, upMigration)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO wheelset_fit_questionnaire_versions(questionnaire_id, version_number, status)
VALUES (1, 4, 'draft');`); err != nil {
		t.Fatal(err)
	}
	expectWheelsetQuestionnaireMigrationRejection(t, tx, downMigration)
	if _, err := tx.ExecContext(t.Context(), "DELETE FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 4"); err != nil {
		t.Fatal(err)
	}

	if _, err := tx.ExecContext(t.Context(), downMigration); err != nil {
		t.Fatalf("roll back riding-use questionnaire migration: %v", err)
	}
	var restoredOldVersion, archivedNewVersion, oldQuestionRestored, archivedHistoricalDraft bool
	if err := tx.QueryRowContext(t.Context(), `
SELECT
    (SELECT status = 'published' FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 1),
    (SELECT status = 'archived' FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 3),
    EXISTS (
        SELECT 1 FROM wheelset_fit_questions
        WHERE questionnaire_version_id = (SELECT id FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 1)
          AND question_key = 'riding_category'
    ),
    (SELECT status = 'archived' FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 2)
`).Scan(&restoredOldVersion, &archivedNewVersion, &oldQuestionRestored, &archivedHistoricalDraft); err != nil {
		t.Fatal(err)
	}
	if !restoredOldVersion || !archivedNewVersion || !oldQuestionRestored || !archivedHistoricalDraft {
		t.Fatalf("rollback did not restore only the prior published state: old_published=%t new_archived=%t old_question=%t historical_draft_stays_archived=%t", restoredOldVersion, archivedNewVersion, oldQuestionRestored, archivedHistoricalDraft)
	}
	assertWheelsetQuestionnaireMigrationSharedKeyState(t, tx)
}

func seedWheelsetQuestionnaireMigrationArchivedUnpublishedVersion(t *testing.T, tx *sql.Tx) {
	t.Helper()
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO wheelset_fit_questionnaire_versions(id, questionnaire_id, version_number, status, published_at)
VALUES (150, 1, 2, 'archived', NULL);
INSERT INTO wheelset_fit_questions(id, questionnaire_version_id, question_key, answer_key, sort_order)
VALUES (150, 150, 'riding_category', 'riding_category', 10);`); err != nil {
		t.Fatalf("seed historical unpublished archived version: %v", err)
	}
}

func TestWheelsetPrimaryRidingUseMigrationRejectsPublishedVersionWithoutTimestamp(t *testing.T) {
	tx := createWheelsetQuestionnaireMigrationTransaction(t)
	seedWheelsetQuestionnaireMigrationFixture(t, tx)
	if _, err := tx.ExecContext(t.Context(), "UPDATE wheelset_fit_questionnaire_versions SET published_at = NULL WHERE questionnaire_id = 1 AND version_number = 1"); err != nil {
		t.Fatal(err)
	}

	expectWheelsetQuestionnaireMigrationRejection(t, tx, readMigrationFile(t, "452_replace_legacy_riding_category_with_primary_riding_use.up.sql"))
	var publishedStillUnchanged bool
	var replacementVersionCount int
	if err := tx.QueryRowContext(t.Context(), `
SELECT
    (SELECT status = 'published' AND published_at IS NULL FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 1),
    (SELECT COUNT(*) FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1)
`).Scan(&publishedStillUnchanged, &replacementVersionCount); err != nil {
		t.Fatal(err)
	}
	if !publishedStillUnchanged || replacementVersionCount != 1 {
		t.Fatalf("invalid published timestamp left partial migration state: original_unchanged=%t versions=%d", publishedStillUnchanged, replacementVersionCount)
	}
}

func seedWheelsetQuestionnaireMigrationSharedKeyReferences(t *testing.T, tx *sql.Tx) {
	t.Helper()
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO wheelset_fit_questionnaires(id, slug) VALUES (2, 'another-wheelset-questionnaire');
INSERT INTO wheelset_fit_questionnaire_versions(id, questionnaire_id, version_number, status, published_at)
VALUES (200, 2, 1, 'published', NOW());
INSERT INTO wheelset_fit_questions(id, questionnaire_version_id, question_key, answer_key, sort_order)
VALUES (200, 200, 'riding_category', 'preferred_use', 10),
       (201, 200, 'other_active_question', 'riding_category', 20);
INSERT INTO selection_configuration_keys(kind, code, display_label, description, is_enabled, sort_order, created_at, updated_at)
VALUES
    ('question_key', 'riding_category', 'existing riding question', 'keep old question key state', TRUE, 10, NOW(), NOW()),
    ('answer_key', 'riding_category', 'existing riding answer', 'keep old answer key state', TRUE, 10, NOW(), NOW()),
    ('answer_key', 'preferred_use', 'existing preferred use', 'keep new answer key state', TRUE, 10, NOW(), NOW());`); err != nil {
		t.Fatalf("seed shared selection-key references: %v", err)
	}
}

func assertWheelsetQuestionnaireMigrationSharedKeyState(t *testing.T, tx *sql.Tx) {
	t.Helper()
	var keysEnabled bool
	var existingDescriptionsPreserved bool
	if err := tx.QueryRowContext(t.Context(), `
SELECT
    BOOL_AND(configuration_key.is_enabled),
    BOOL_AND(configuration_key.description = expected.description)
FROM selection_configuration_keys configuration_key
JOIN (
    VALUES
        ('question_key', 'riding_category', 'keep old question key state'),
        ('answer_key', 'riding_category', 'keep old answer key state'),
        ('question_key', 'primary_riding_use', '主要骑行用途偏好问题'),
        ('answer_key', 'preferred_use', 'keep new answer key state')
) AS expected(kind, code, description)
  ON expected.kind = configuration_key.kind AND expected.code = configuration_key.code
`).Scan(&keysEnabled, &existingDescriptionsPreserved); err != nil {
		t.Fatal(err)
	}
	if !keysEnabled || !existingDescriptionsPreserved {
		t.Fatalf("migration changed shared selection keys: all_enabled=%t descriptions_preserved=%t", keysEnabled, existingDescriptionsPreserved)
	}
}

func TestWheelsetPrimaryRidingUseMigrationRejectsAnOpenDraftWithoutPartialChanges(t *testing.T) {
	tx := createWheelsetQuestionnaireMigrationTransaction(t)
	seedWheelsetQuestionnaireMigrationFixture(t, tx)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO wheelset_fit_questionnaire_versions(questionnaire_id, version_number, status)
VALUES (1, 2, 'draft');`); err != nil {
		t.Fatal(err)
	}

	expectWheelsetQuestionnaireMigrationRejection(t, tx, readMigrationFile(t, "452_replace_legacy_riding_category_with_primary_riding_use.up.sql"))
	var versionCount, newKeyCount int
	if err := tx.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM wheelset_fit_questionnaire_versions").Scan(&versionCount); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM selection_configuration_keys WHERE code IN ('primary_riding_use', 'preferred_use')").Scan(&newKeyCount); err != nil {
		t.Fatal(err)
	}
	if versionCount != 2 || newKeyCount != 0 {
		t.Fatalf("draft rejection left partial migration state: versions=%d new_keys=%d", versionCount, newKeyCount)
	}
}

func TestWheelsetPrimaryRidingUseMigrationRejectsDisabledSharedKeysWithoutChangingPublishedVersion(t *testing.T) {
	tx := createWheelsetQuestionnaireMigrationTransaction(t)
	seedWheelsetQuestionnaireMigrationFixture(t, tx)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO selection_configuration_keys(kind, code, display_label, description, is_enabled, sort_order, created_at, updated_at)
VALUES ('answer_key', 'preferred_use', 'Disabled existing key', 'preserve disabled state', FALSE, 10, NOW(), NOW());`); err != nil {
		t.Fatal(err)
	}

	expectWheelsetQuestionnaireMigrationRejection(t, tx, readMigrationFile(t, "452_replace_legacy_riding_category_with_primary_riding_use.up.sql"))
	var versionCount int
	var oldVersionStillPublished bool
	var existingKeyStillDisabled bool
	if err := tx.QueryRowContext(t.Context(), `
SELECT COUNT(*),
       (SELECT status = 'published' FROM wheelset_fit_questionnaire_versions WHERE version_number = 1),
       (SELECT NOT is_enabled FROM selection_configuration_keys WHERE kind = 'answer_key' AND code = 'preferred_use')
FROM wheelset_fit_questionnaire_versions`).Scan(&versionCount, &oldVersionStillPublished, &existingKeyStillDisabled); err != nil {
		t.Fatal(err)
	}
	if versionCount != 1 || !oldVersionStillPublished || !existingKeyStillDisabled {
		t.Fatalf("disabled shared-key rejection changed existing data: versions=%d old_published=%t key_disabled=%t", versionCount, oldVersionStillPublished, existingKeyStillDisabled)
	}
}

func TestWheelsetPrimaryRidingUseMigrationRejectsDisabledLegacyKeysWithoutChangingPublishedVersion(t *testing.T) {
	tx := createWheelsetQuestionnaireMigrationTransaction(t)
	seedWheelsetQuestionnaireMigrationFixture(t, tx)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO selection_configuration_keys(kind, code, display_label, description, is_enabled, sort_order, created_at, updated_at)
VALUES ('question_key', 'riding_category', 'Disabled existing key', 'preserve disabled state', FALSE, 10, NOW(), NOW());`); err != nil {
		t.Fatal(err)
	}

	expectWheelsetQuestionnaireMigrationRejection(t, tx, readMigrationFile(t, "452_replace_legacy_riding_category_with_primary_riding_use.up.sql"))
	var versionCount int
	var oldVersionStillPublished bool
	var existingKeyStillDisabled bool
	if err := tx.QueryRowContext(t.Context(), `
SELECT COUNT(*),
       (SELECT status = 'published' FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1 AND version_number = 1),
       (SELECT NOT is_enabled FROM selection_configuration_keys WHERE kind = 'question_key' AND code = 'riding_category')
FROM wheelset_fit_questionnaire_versions WHERE questionnaire_id = 1`).Scan(&versionCount, &oldVersionStillPublished, &existingKeyStillDisabled); err != nil {
		t.Fatal(err)
	}
	if versionCount != 1 || !oldVersionStillPublished || !existingKeyStillDisabled {
		t.Fatalf("disabled legacy-key rejection changed existing data: versions=%d old_published=%t key_disabled=%t", versionCount, oldVersionStillPublished, existingKeyStillDisabled)
	}
}

func createWheelsetQuestionnaireMigrationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	host, username, password := os.Getenv("DB_HOST"), os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD")
	if host == "" || username == "" || password == "" {
		t.Skip("PostgreSQL integration environment is not configured")
	}
	port, databaseName := os.Getenv("DB_PORT"), os.Getenv("DB_NAME")
	if port == "" {
		port = "5432"
	}
	if databaseName == "" {
		databaseName = "postgres"
	}
	connectionURL := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(username, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + databaseName,
		RawQuery: "sslmode=disable&connect_timeout=5",
	}
	db, err := sql.Open("postgres", connectionURL.String())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		cancel()
		_ = db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = tx.Rollback()
		cancel()
		_ = db.Close()
	})
	if _, err := tx.ExecContext(ctx, wheelsetQuestionnaireMigrationFixtureSchema); err != nil {
		t.Fatal(err)
	}
	return tx
}

func seedWheelsetQuestionnaireMigrationFixture(t *testing.T, tx *sql.Tx) {
	t.Helper()
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO wheelset_fit_questionnaires(id, slug) VALUES (1, 'wheelset-fit');
INSERT INTO wheelset_fit_questionnaire_versions(id, questionnaire_id, version_number, status, published_at, published_by)
VALUES (100, 1, 1, 'published', NOW(), 7);
INSERT INTO wheelset_fit_questions(id, questionnaire_version_id, question_key, answer_key, sort_order)
VALUES (100, 100, 'riding_category', 'riding_category', 10), (101, 100, 'wheel_size', 'wheel_size', 20);
INSERT INTO wheelset_fit_question_translations(question_id, locale, prompt, help_title, help_body)
VALUES
    (100, 'zh_cn', '旧用途题', '帮助', '旧用途说明'),
    (100, 'en', 'Old use question', 'Help', 'Old use explanation'),
    (101, 'zh_cn', '轮径', '帮助', '轮径用于商品规格筛选。'),
    (101, 'en', 'Wheel size', 'Help', 'Wheel size filters product specifications.');
INSERT INTO wheelset_fit_question_options(id, question_id, option_key, answer_value, sort_order, is_unknown)
VALUES
    (100, 100, 'mtb', 'mtb', 10, FALSE),
    (101, 100, 'unknown', 'unknown', 20, TRUE),
    (102, 101, 'size_700c', '700c', 10, FALSE),
    (103, 101, 'unknown', 'unknown', 20, TRUE);
INSERT INTO wheelset_fit_question_option_translations(option_id, locale, label, description)
VALUES
    (100, 'zh_cn', '山地车', ''), (100, 'en', 'Mountain bike', ''),
    (101, 'zh_cn', '不确定', '让客服确认。'), (101, 'en', 'Not sure', 'Ask support to confirm.'),
    (102, 'zh_cn', '700C', ''), (102, 'en', '700C', ''),
    (103, 'zh_cn', '不确定', '让客服确认。'), (103, 'en', 'Not sure', 'Ask support to confirm.');`); err != nil {
		t.Fatalf("seed wheelset questionnaire migration fixture: %v", err)
	}
}

func expectWheelsetQuestionnaireMigrationRejection(t *testing.T, tx *sql.Tx, statement string) {
	t.Helper()
	if _, err := tx.ExecContext(t.Context(), "SAVEPOINT expected_wheelset_questionnaire_migration_rejection"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), statement); err == nil {
		t.Fatal("expected wheelset questionnaire migration to reject the current state")
	}
	if _, err := tx.ExecContext(t.Context(), "ROLLBACK TO SAVEPOINT expected_wheelset_questionnaire_migration_rejection"); err != nil {
		t.Fatal(err)
	}
}

const wheelsetQuestionnaireMigrationFixtureSchema = `
CREATE TEMP TABLE wheelset_fit_questionnaires (
    id BIGINT PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE
);
CREATE TEMP TABLE wheelset_fit_questionnaire_versions (
    id BIGSERIAL PRIMARY KEY,
    questionnaire_id BIGINT NOT NULL,
    version_number INTEGER NOT NULL,
    status TEXT NOT NULL,
    published_at TIMESTAMPTZ,
    published_by BIGINT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(questionnaire_id, version_number)
);
CREATE UNIQUE INDEX wheelset_questionnaire_fixture_one_published
    ON wheelset_fit_questionnaire_versions(questionnaire_id) WHERE status = 'published';
CREATE UNIQUE INDEX wheelset_questionnaire_fixture_one_draft
    ON wheelset_fit_questionnaire_versions(questionnaire_id) WHERE status = 'draft';
CREATE TEMP TABLE wheelset_fit_questions (
    id BIGSERIAL PRIMARY KEY,
    questionnaire_version_id BIGINT NOT NULL,
    question_key TEXT NOT NULL,
    answer_key TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    input_mode TEXT NOT NULL DEFAULT 'single_choice',
    is_required BOOLEAN NOT NULL DEFAULT TRUE,
    allow_unknown BOOLEAN NOT NULL DEFAULT TRUE,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    source_revision INTEGER NOT NULL DEFAULT 1,
    UNIQUE(questionnaire_version_id, question_key),
    UNIQUE(questionnaire_version_id, sort_order)
);
CREATE TEMP TABLE wheelset_fit_question_translations (
    id BIGSERIAL PRIMARY KEY,
    question_id BIGINT NOT NULL,
    locale TEXT NOT NULL,
    prompt TEXT NOT NULL DEFAULT '',
    help_title TEXT NOT NULL DEFAULT '',
    help_body TEXT NOT NULL DEFAULT '',
    source_revision INTEGER NOT NULL DEFAULT 1,
    translated_revision INTEGER NOT NULL DEFAULT 0,
    UNIQUE(question_id, locale)
);
CREATE TEMP TABLE wheelset_fit_question_options (
    id BIGSERIAL PRIMARY KEY,
    question_id BIGINT NOT NULL,
    option_key TEXT NOT NULL,
    answer_value TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    is_unknown BOOLEAN NOT NULL DEFAULT FALSE,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    product_filter_effects JSONB NOT NULL DEFAULT '{}'::jsonb,
    source_revision INTEGER NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(question_id, option_key),
    UNIQUE(question_id, sort_order)
);
CREATE TEMP TABLE wheelset_fit_question_option_translations (
    id BIGSERIAL PRIMARY KEY,
    option_id BIGINT NOT NULL,
    locale TEXT NOT NULL,
    label TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    source_revision INTEGER NOT NULL DEFAULT 1,
    translated_revision INTEGER NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(option_id, locale)
);
CREATE TEMP TABLE selection_configuration_keys (
    kind TEXT NOT NULL,
    code TEXT NOT NULL,
    display_label TEXT NOT NULL,
    description TEXT NOT NULL,
    is_enabled BOOLEAN NOT NULL,
    sort_order INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY(kind, code)
);
SET LOCAL search_path TO pg_temp;
`
