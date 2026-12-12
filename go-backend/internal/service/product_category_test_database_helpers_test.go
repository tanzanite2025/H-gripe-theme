package service

import (
	"testing"

	"commerce-platform/internal/domain/product"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newProductCategoryServiceTestDatabase(t *testing.T) *gorm.DB {
	t.Helper()

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open product category test database: %v", err)
	}
	databasePool, err := database.DB()
	if err != nil {
		t.Fatalf("get product category test database pool: %v", err)
	}
	databasePool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = databasePool.Close() })

	if err := database.AutoMigrate(&product.ProductCategory{}, &product.ProductCategoryTranslation{}); err != nil {
		t.Fatalf("create product category test tables: %v", err)
	}
	if err := database.Exec(`
CREATE TABLE products (
    id INTEGER PRIMARY KEY,
    product_category_id INTEGER,
    deleted_at DATETIME
)`).Error; err != nil {
		t.Fatalf("create product category reference table: %v", err)
	}

	return database
}
