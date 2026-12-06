package migrations_test

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
)

func TestSystemProductCategoryParentEditMigrationAllowsEveryProtectedCategoryToMove(t *testing.T) {
	tx := createCarbonRimSystemCategoryMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO product_categories (id, name, slug, depth, is_enabled)
VALUES (700, 'Flagship Products', 'wheelset', 1, TRUE),
       (800, 'Campaigns', 'campaigns', 1, TRUE),
       (802, 'Brand Products', 'brand-products', 1, TRUE);
INSERT INTO product_categories (id, parent_id, name, slug, depth, is_enabled)
VALUES (801, 800, 'Seasonal Products', 'seasonal-products', 2, TRUE),
       (701, 317, 'Tires', 'tire', 2, TRUE),
       (702, 317, 'Spokes', 'spokes', 2, TRUE),
       (703, 317, 'Spoke Repair Kits', 'spoke-repair-kits', 2, TRUE),
       (704, 317, 'Hubs', 'hub', 2, TRUE);`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "432_seed_and_protect_carbon_rim_system_category_and_require_dedicated_product_binding.up.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), `
CREATE FUNCTION protect_bicycle_tire_system_category_identity_and_tree_position()
RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN IF TG_OP='DELETE' THEN RETURN OLD; END IF; RETURN NEW; END $$;
CREATE TRIGGER protect_bicycle_tire_system_category_identity_and_tree_position
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_bicycle_tire_system_category_identity_and_tree_position();
CREATE FUNCTION protect_wheelset_system_category_identity()
RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN IF TG_OP='DELETE' THEN RETURN OLD; END IF; RETURN NEW; END $$;
CREATE TRIGGER protect_wheelset_system_category_identity
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_wheelset_system_category_identity();
CREATE FUNCTION protect_spokes_system_category_identity_and_tree_position()
RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN IF TG_OP='DELETE' THEN RETURN OLD; END IF; RETURN NEW; END $$;
CREATE TRIGGER protect_spokes_system_category_identity_and_tree_position
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_spokes_system_category_identity_and_tree_position();
CREATE FUNCTION protect_hub_system_category_identity_and_tree_position()
RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN IF TG_OP='DELETE' THEN RETURN OLD; END IF; RETURN NEW; END $$;
CREATE TRIGGER protect_hub_system_category_identity_and_tree_position
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_hub_system_category_identity_and_tree_position();`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "465_move_carbon_rim_category_under_flagship_products.up.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "466_allow_system_product_category_parent_edits.up.sql")); err != nil {
		t.Fatal(err)
	}

	originalSystemCategoryIdentities := make(map[string]int64, 7)
	rows, err := tx.QueryContext(t.Context(), `SELECT slug, id FROM product_categories WHERE slug IN ('wheelset', 'wheel-components', 'carbon-rim', 'tire', 'spoke-repair-kits', 'spokes', 'hub')`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var slug string
		var id int64
		if err := rows.Scan(&slug, &id); err != nil {
			t.Fatal(err)
		}
		originalSystemCategoryIdentities[slug] = id
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if len(originalSystemCategoryIdentities) != 7 {
		t.Fatalf("loaded %d protected system category identities, want 7", len(originalSystemCategoryIdentities))
	}
	var originalCarbonRimProductCategoryID int64
	if err := tx.QueryRowContext(t.Context(), `SELECT product_category_id FROM products WHERE product_type='carbon_rim' ORDER BY id LIMIT 1`).Scan(&originalCarbonRimProductCategoryID); err != nil {
		t.Fatal(err)
	}

	if _, err := tx.ExecContext(t.Context(), `
UPDATE product_categories SET parent_id=800, depth=2 WHERE slug='wheel-components';
UPDATE product_categories SET parent_id=801, depth=3 WHERE slug IN ('tire', 'carbon-rim');
UPDATE product_categories SET parent_id=621, depth=2 WHERE slug IN ('wheelset', 'spokes');
UPDATE product_categories SET parent_id=700, depth=3 WHERE slug='spoke-repair-kits';
UPDATE product_categories SET parent_id=NULL, depth=1 WHERE slug='hub';
SET CONSTRAINTS ALL IMMEDIATE;`); err != nil {
		t.Fatalf("all protected system categories must be movable to any valid selected parent: %v", err)
	}

	for slug, originalID := range originalSystemCategoryIdentities {
		var actualID int64
		if err := tx.QueryRowContext(t.Context(), `SELECT id FROM product_categories WHERE slug=$1`, slug).Scan(&actualID); err != nil {
			t.Fatal(err)
		}
		if actualID != originalID {
			t.Fatalf("moving %s changed its protected id from %d to %d", slug, originalID, actualID)
		}
	}
	var carbonProducts int
	if err := tx.QueryRowContext(t.Context(), `SELECT count(*) FROM products WHERE product_type='carbon_rim' AND product_category_id=$1`, originalCarbonRimProductCategoryID).Scan(&carbonProducts); err != nil {
		t.Fatal(err)
	}
	if carbonProducts != 3 {
		t.Fatalf("moving system categories changed carbon-rim product bindings: got %d, want 3", carbonProducts)
	}

	for _, slug := range []string{"wheelset", "wheel-components", "carbon-rim", "tire", "spoke-repair-kits", "spokes", "hub"} {
		for _, mutation := range []string{
			fmt.Sprintf("UPDATE product_categories SET slug='renamed-%s' WHERE slug='%s'", slug, slug),
			fmt.Sprintf("UPDATE product_categories SET id=id + 100000 WHERE slug='%s'", slug),
			fmt.Sprintf("UPDATE product_categories SET is_enabled=FALSE WHERE slug='%s'", slug),
			fmt.Sprintf("DELETE FROM product_categories WHERE slug='%s'", slug),
		} {
			expectCarbonRimMigrationStatementRejection(t, tx, mutation)
		}
	}
	expectCarbonRimMigrationStatementRejection(t, tx, `UPDATE product_categories SET parent_id=id WHERE slug='carbon-rim'; SET CONSTRAINTS ALL IMMEDIATE`)
	expectCarbonRimMigrationStatementRejection(t, tx, `UPDATE product_categories SET depth=1 WHERE slug='seasonal-products'`)
	expectCarbonRimMigrationStatementRejection(t, tx, `UPDATE product_categories SET is_enabled=FALSE WHERE slug='campaigns'`)

	if _, err := tx.ExecContext(t.Context(), "SET CONSTRAINTS ALL DEFERRED"); err != nil {
		t.Fatal(err)
	}
}

func TestSystemProductCategoryParentEditMigrationUsesGenericIdentityAndPathGuards(t *testing.T) {
	up := readMigrationFile(t, "466_allow_system_product_category_parent_edits.up.sql")
	for _, required := range []string{
		"CREATE FUNCTION serialize_product_category_hierarchy_writes()",
		"PERFORM pg_advisory_xact_lock(179002)",
		"FOR EACH STATEMENT EXECUTE FUNCTION serialize_product_category_hierarchy_writes()",
		"protect_system_product_category_identity_and_enabled_state",
		"validate_system_product_category_paths",
		"CREATE CONSTRAINT TRIGGER validate_system_product_category_paths",
		"DEFERRABLE INITIALLY DEFERRED",
		"'spoke-repair-kits'",
		"path.edges_valid AND path.ancestor_depth = parent.depth + 1",
	} {
		if !strings.Contains(up, required) {
			t.Errorf("system product category migration is missing %q", required)
		}
	}
	for _, forbidden := range []string{
		"parent.slug = 'wheel-components'",
		"must remain directly under wheel-components",
		"must remain an enabled root category",
	} {
		if strings.Contains(up, forbidden) {
			t.Errorf("system category location must remain editable; found fixed-parent rule %q", forbidden)
		}
	}
}

func TestSystemProductCategoryParentEditMigrationSerializesConcurrentHierarchyChanges(t *testing.T) {
	database := openSystemProductCategoryConcurrencyTestDatabase(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	schemaName := fmt.Sprintf("system_category_concurrency_%d_%d", os.Getpid(), time.Now().UnixNano())
	quotedSchemaName := pq.QuoteIdentifier(schemaName)
	if _, err := database.ExecContext(ctx, "CREATE SCHEMA "+quotedSchemaName); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = database.ExecContext(context.Background(), "DROP SCHEMA IF EXISTS "+quotedSchemaName+" CASCADE")
	})

	setupTransaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := setupTransaction.ExecContext(ctx, "SET LOCAL search_path TO "+quotedSchemaName); err != nil {
		t.Fatal(err)
	}
	if _, err := setupTransaction.ExecContext(ctx, `
CREATE TABLE product_categories (
    id BIGINT PRIMARY KEY,
    parent_id BIGINT REFERENCES product_categories(id),
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    depth INTEGER NOT NULL,
    is_enabled BOOLEAN NOT NULL
);
INSERT INTO product_categories (id, name, slug, depth, is_enabled)
VALUES (10, 'Flagship Products', 'wheelset', 1, TRUE),
       (20, 'Wheel Components', 'wheel-components', 1, TRUE);
INSERT INTO product_categories (id, parent_id, name, slug, depth, is_enabled)
VALUES (11, 10, 'Carbon Rims', 'carbon-rim', 2, TRUE),
       (21, 20, 'Tires', 'tire', 2, TRUE),
       (22, 20, 'Spoke Repair Kits', 'spoke-repair-kits', 2, TRUE),
       (23, 20, 'Spokes', 'spokes', 2, TRUE),
       (24, 20, 'Hubs', 'hub', 2, TRUE);`); err != nil {
		t.Fatal(err)
	}
	for _, triggerName := range []string{
		"protect_carbon_rim_system_category_identity_and_tree_position",
		"protect_bicycle_tire_system_category_identity_and_tree_position",
		"protect_wheelset_system_category_identity",
		"protect_spokes_system_category_identity_and_tree_position",
		"protect_hub_system_category_identity_and_tree_position",
	} {
		quotedTriggerName := pq.QuoteIdentifier(triggerName)
		triggerSQL := "CREATE FUNCTION " + quotedTriggerName + "() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF TG_OP='DELETE' THEN RETURN OLD; END IF; RETURN NEW; END $$; " +
			"CREATE TRIGGER " + quotedTriggerName + " BEFORE INSERT OR UPDATE OR DELETE ON product_categories FOR EACH ROW EXECUTE FUNCTION " + quotedTriggerName + "()"
		if _, err := setupTransaction.ExecContext(ctx, triggerSQL); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := setupTransaction.ExecContext(ctx, readMigrationFile(t, "466_allow_system_product_category_parent_edits.up.sql")); err != nil {
		t.Fatal(err)
	}
	if err := setupTransaction.Commit(); err != nil {
		t.Fatal(err)
	}

	firstTransaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer firstTransaction.Rollback()
	if _, err := firstTransaction.ExecContext(ctx, "SET LOCAL search_path TO "+quotedSchemaName); err != nil {
		t.Fatal(err)
	}
	if _, err := firstTransaction.ExecContext(ctx, `
UPDATE product_categories SET parent_id=20, depth=2 WHERE slug='wheelset';
UPDATE product_categories SET depth=3 WHERE slug='carbon-rim';`); err != nil {
		t.Fatal(err)
	}

	secondTransaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer secondTransaction.Rollback()
	if _, err := secondTransaction.ExecContext(ctx, "SET LOCAL search_path TO "+quotedSchemaName); err != nil {
		t.Fatal(err)
	}
	var waitingBackendID int
	if err := secondTransaction.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&waitingBackendID); err != nil {
		t.Fatal(err)
	}
	secondUpdateResult := make(chan error, 1)
	go func() {
		_, updateErr := secondTransaction.ExecContext(ctx, "UPDATE product_categories SET parent_id=10, depth=2 WHERE slug='wheel-components'")
		secondUpdateResult <- updateErr
	}()

	if err := waitForSystemCategoryAdvisoryWriteLock(ctx, t, database, waitingBackendID); err != nil {
		t.Fatal(err)
	}
	if err := firstTransaction.Commit(); err != nil {
		t.Fatalf("first valid hierarchy change failed: %v", err)
	}
	if err := <-secondUpdateResult; err != nil {
		t.Fatalf("second hierarchy update did not resume after the first transaction: %v", err)
	}
	if err := secondTransaction.Commit(); err == nil {
		t.Fatal("concurrent category changes formed a cycle instead of rejecting the second commit")
	}
}

func openSystemProductCategoryConcurrencyTestDatabase(t *testing.T) *sql.DB {
	t.Helper()
	host, username, password := os.Getenv("DB_HOST"), os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD")
	if host == "" || username == "" || password == "" {
		t.Skip("PostgreSQL integration environment is not configured")
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	databaseName := os.Getenv("DB_NAME")
	if databaseName == "" {
		databaseName = "postgres"
	}
	databaseURL := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(username, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + databaseName,
		RawQuery: "sslmode=disable&connect_timeout=5",
	}
	database, err := sql.Open("postgres", databaseURL.String())
	if err != nil {
		t.Fatal(err)
	}
	database.SetMaxOpenConns(4)
	t.Cleanup(func() { _ = database.Close() })
	if err := database.PingContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	return database
}

func waitForSystemCategoryAdvisoryWriteLock(ctx context.Context, t *testing.T, database *sql.DB, backendID int) error {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var waiting bool
		err := database.QueryRowContext(ctx, `
SELECT EXISTS (
    SELECT 1 FROM pg_locks
    WHERE pid=$1 AND locktype='advisory' AND NOT granted
)`, backendID).Scan(&waiting)
		if err != nil {
			return err
		}
		if waiting {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return fmt.Errorf("PostgreSQL backend %d did not wait for the category hierarchy advisory lock", backendID)
}
