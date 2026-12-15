package product

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"commerce-platform/internal/domain/currency"
	productdomain "commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestGetProductAllowsNumericSlugWithoutIDLookup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.ProductSpecificationTemplate{},
		&productdomain.SpecDefinition{},
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductSpecValue{},
		&productdomain.ProductVariant{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	item := productdomain.Product{
		SKU:        "NUMERIC-SLUG",
		Name:       "Numeric Slug Product",
		Slug:       "321313121",
		Status:     "active",
		Locale:     "en",
		PriceMinor: 9900,
		Stock:      5,
		Variants: []productdomain.ProductVariant{
			{
				SKU:        "NUMERIC-SLUG-VAR",
				Title:      "Default",
				PriceMinor: 9900,
				Stock:      5,
				IsActive:   true,
				IsDefault:  true,
			},
		},
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	router := gin.New()
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	router.GET("/products/:id", handler.GetProduct)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/321313121", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected numeric slug to return 200, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"slug":"321313121"`) {
		t.Fatalf("expected response to include numeric slug, got %s", response.Body.String())
	}
}

func TestGetProductReturnsNotFoundForMissingProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.ProductSpecificationTemplate{},
		&productdomain.SpecDefinition{},
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductSpecValue{},
		&productdomain.ProductVariant{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	router := gin.New()
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	router.GET("/products/:id", handler.GetProduct)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/missing-product", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("expected missing product to return 404, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"code":"not_found"`) {
		t.Fatalf("expected not_found response, got %s", response.Body.String())
	}
}

func TestGetProductReturnsInternalErrorForRepositoryFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.ProductSpecificationTemplate{},
		&productdomain.SpecDefinition{},
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductSpecValue{},
		&productdomain.ProductVariant{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("unwrap test db: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close test db: %v", err)
	}

	router := gin.New()
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	router.GET("/products/:id", handler.GetProduct)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/transient-db-error", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected repository failure to return 500, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"code":"internal_error"`) {
		t.Fatalf("expected internal_error response, got %s", response.Body.String())
	}
}

func TestListProductsFiltersFeaturedResultsByProductCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.ProductCategory{},
		&productdomain.ProductCategoryTranslation{},
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductVariant{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	wheelsetCategory := productdomain.ProductCategory{
		Name:      "Wheelsets",
		Slug:      "wheelset",
		Depth:     1,
		IsEnabled: true,
	}
	rimCategory := productdomain.ProductCategory{
		Name:      "Rims",
		Slug:      "rim",
		Depth:     1,
		IsEnabled: true,
	}
	if err := db.Create(&wheelsetCategory).Error; err != nil {
		t.Fatalf("seed wheelset category: %v", err)
	}
	if err := db.Create(&rimCategory).Error; err != nil {
		t.Fatalf("seed rim category: %v", err)
	}

	createProduct := func(categoryID uint, slug string, featured bool) {
		categoryIDCopy := categoryID
		item := productdomain.Product{
			ProductCategoryID: &categoryIDCopy,
			SKU:               strings.ToUpper(slug),
			Name:              slug,
			Slug:              slug,
			Status:            "active",
			Locale:            "en",
			Featured:          featured,
			PriceMinor:        10000,
		}
		if err := db.Create(&item).Error; err != nil {
			t.Fatalf("seed product %s: %v", slug, err)
		}
		if err := db.Create(&productdomain.ProductVariant{
			ProductID:  item.ID,
			SKU:        strings.ToUpper(slug) + "-VAR",
			Title:      "Default",
			PriceMinor: 10000,
			Stock:      1,
			IsDefault:  true,
			IsActive:   true,
		}).Error; err != nil {
			t.Fatalf("seed product variant %s: %v", slug, err)
		}
	}

	createProduct(wheelsetCategory.ID, "wheelset-featured", true)
	createProduct(wheelsetCategory.ID, "wheelset-regular", false)
	createProduct(rimCategory.ID, "rim-featured", true)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("locale", "en")
		c.Next()
	})
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	router.GET("/products", handler.ListProducts)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products?featured=true&product_category=wheelset", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected featured wheelsets response to return 200, got %d: %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	if !strings.Contains(body, `"slug":"wheelset-featured"`) {
		t.Fatalf("expected featured wheelset in response, got %s", body)
	}
	if strings.Contains(body, `"slug":"wheelset-regular"`) || strings.Contains(body, `"slug":"rim-featured"`) {
		t.Fatalf("response ignored featured wheelset scope: %s", body)
	}
	if !strings.Contains(body, `"page":1`) || !strings.Contains(body, `"total":1`) {
		t.Fatalf("response omitted product pagination metadata: %s", body)
	}
}

func TestListProductsAppliesDedicatedWheelsetProductFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.ProductCategory{},
		&productdomain.ProductCategoryTranslation{},
		&productdomain.ProductSpecificationTemplate{},
		&productdomain.SpecDefinition{},
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductSpecValue{},
		&productdomain.ProductVariant{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	wheelsetCategory := productdomain.ProductCategory{
		Name:            "Wheelsets",
		Slug:            productdomain.ProductTypeWheelset,
		PublicRouteSlug: "carbon-wheelset",
		Depth:           1,
		IsEnabled:       true,
	}
	if err := db.Create(&wheelsetCategory).Error; err != nil {
		t.Fatalf("seed wheelset category: %v", err)
	}

	createWheelset := func(slug, frontWheelSize, rearWheelSize string) {
		categoryID := wheelsetCategory.ID
		item := productdomain.Product{
			ProductType:       productdomain.ProductTypeWheelset,
			ProductCategoryID: &categoryID,
			WheelsetSpecification: &productdomain.WheelsetSpecification{
				SchemaVersion: 5,
				RidingUses:    []string{"trail"},
				FrontWheel: productdomain.WheelsetProductWheelSpecification{
					WheelSize:             frontWheelSize,
					SpokeHoleCount:        24,
					LeftSideLacingPattern: "2-cross", RightSideLacingPattern: "2-cross",
				},
				RearWheel: productdomain.WheelsetProductWheelSpecification{
					WheelSize:             rearWheelSize,
					SpokeHoleCount:        24,
					LeftSideLacingPattern: "2-cross", RightSideLacingPattern: "2-cross",
				},
			},
			Name:   slug,
			Slug:   slug,
			Status: "active",
			Locale: "en",
		}
		if err := db.Create(&item).Error; err != nil {
			t.Fatalf("seed wheelset product %s: %v", slug, err)
		}
		if err := db.Create(&productdomain.ProductVariant{
			ProductID:  item.ID,
			SKU:        strings.ToUpper(slug) + "-VAR",
			Title:      "Default",
			PriceMinor: 10000,
			Stock:      1,
			IsDefault:  true,
			IsActive:   true,
		}).Error; err != nil {
			t.Fatalf("seed wheelset product variant %s: %v", slug, err)
		}
	}

	createWheelset("wheelset-mixed-diameter", "29", "27.5")
	createWheelset("wheelset-matching-diameter", "29", "29")

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("locale", "en")
		c.Next()
	})
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	router.GET("/products", handler.ListProducts)

	response := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/products?product_category=carbon-wheelset&attributes=%7B%22wheel_size%22%3A%5B%2229%22%5D%7D", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected filtered wheelset response to return 200, got %d: %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	if !strings.Contains(body, `"slug":"wheelset-matching-diameter"`) {
		t.Fatalf("expected matching wheelset in response, got %s", body)
	}
	if strings.Contains(body, `"slug":"wheelset-mixed-diameter"`) || !strings.Contains(body, `"total":1`) {
		t.Fatalf("response did not apply the product-level whole-wheelset size filter: %s", body)
	}

	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/products?product_category=carbon-rim&attributes=%7B%22front_axle%22%3A%5B%22front_ta_15x110%22%5D%7D", nil)
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "does not belong to category") {
		t.Fatalf("expected cross-category axle filter to be rejected, got %d: %s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/products?product_category=tire&attributes%5Bfront_axle%5D%5B%5D=front_ta_15x110", nil)
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "does not belong to category") {
		t.Fatalf("expected bracket-form cross-category axle filter to be rejected, got %d: %s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/products?attributes=%7B%22wheel_size%22%3A%5B%2229%22%5D%7D", nil)
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "exactly one product category") {
		t.Fatalf("expected specification filter without a category to be rejected, got %d: %s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/products?product_category=wheelset&product_category=hub&attributes=%7B%22front_axle%22%3A%5B%22front_ta_15x110%22%5D%7D", nil)
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "exactly one product category") {
		t.Fatalf("expected repeated categories with filters to be rejected, got %d: %s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/products?product_category=tire&attributes=not-json", nil)
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "JSON object") {
		t.Fatalf("expected malformed specification filters to be rejected, got %d: %s", response.Code, response.Body.String())
	}
}

func TestValidatePublicProductCategorySpecificFilters(t *testing.T) {
	testCases := []struct {
		name       string
		category   string
		ridingUse  string
		attributes map[string][]string
		wantError  bool
	}{
		{
			name:       "wheelset wheel size and axle filters",
			category:   "wheelset",
			attributes: map[string][]string{"wheel_size": {"29"}, "front_axle": {"front_ta_15x110"}},
		},
		{
			name:     "carbon rim wheel size and riding use",
			category: "carbon-rim", ridingUse: "road",
			attributes: map[string][]string{"wheel_size": {"700C"}},
		},
		{
			name:       "hub axle filters",
			category:   "hub",
			attributes: map[string][]string{"front_axle": {"front_ta_15x100"}, "rear_axle": {"rear_ta_12x142"}},
		},
		{
			name:     "tire wheel size and tubeless support",
			category: "tire", ridingUse: "gravel",
			attributes: map[string][]string{"wheel_size": {"622"}, "tire_tubeless_support": {"true"}},
		},
		{
			name:     "wheelset route alias",
			category: "carbon-wheelset", ridingUse: "road",
			attributes: map[string][]string{"wheel_size": {"29"}},
		},
		{
			name:     "wheelset field on a tire",
			category: "tire", attributes: map[string][]string{"front_axle": {"front_ta_15x110"}}, wantError: true,
		},
		{
			name:     "tire field on a hub",
			category: "hub", attributes: map[string][]string{"tire_tubeless_support": {"true"}}, wantError: true,
		},
		{
			name:       "wheelset field without a category",
			attributes: map[string][]string{"wheel_size": {"29"}}, wantError: true,
		},
		{
			name:       "empty field without a category",
			attributes: map[string][]string{"wheel_size": {}}, wantError: true,
		},
		{
			name:     "riding use on a hub",
			category: "hub", ridingUse: "road", wantError: true,
		},
		{
			name:      "riding use without a category",
			ridingUse: "road", wantError: true,
		},
		{
			name:     "multiple categories with specifications",
			category: "wheelset,hub", attributes: map[string][]string{"front_axle": {"front_ta_15x110"}}, wantError: true,
		},
		{
			name:     "unsupported category with specifications",
			category: "spokes", attributes: map[string][]string{"material": {"carbon_fiber"}}, wantError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := validatePublicProductCategoryAndRidingUseFilters(testCase.category, testCase.ridingUse, testCase.attributes)
			if testCase.wantError && err == nil {
				t.Fatal("expected category-specific product filter validation to fail")
			}
			if !testCase.wantError && err != nil {
				t.Fatalf("expected category-specific product filter validation to pass, got %v", err)
			}
		})
	}
}

func TestListPublicChatProductsRejectsCrossCategorySpecificationFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/products/chat", NewHandler(nil).ListPublicChatProducts)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet,
		"/products/chat?product_category=tire&attributes=%7B%22freehub%22%3A%5B%22HG%22%5D%7D", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "does not belong to category") {
		t.Fatalf("expected chat product API to reject cross-category specification filters, got %d: %s", response.Code, response.Body.String())
	}
}

func TestListProductsTireGuideCategoryUsesCategoryTreeInsteadOfKeywordOrTemplate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.ProductCategory{},
		&productdomain.ProductCategoryTranslation{},
		&productdomain.ProductSpecificationTemplate{},
		&productdomain.SpecDefinition{},
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductVariant{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	wheelComponents := productdomain.ProductCategory{
		Name: "Wheel Components", Slug: "wheel-components", Depth: 1, IsEnabled: true,
	}
	if err := db.Create(&wheelComponents).Error; err != nil {
		t.Fatalf("seed wheel components category: %v", err)
	}
	tireCategory := productdomain.ProductCategory{
		ParentID: &wheelComponents.ID, Name: "Tires", Slug: "tire", Depth: 2, IsEnabled: true,
	}
	rimCategory := productdomain.ProductCategory{
		ParentID: &wheelComponents.ID, Name: "Rims", Slug: "rim", Depth: 2, IsEnabled: true,
	}
	if err := db.Create(&tireCategory).Error; err != nil {
		t.Fatalf("seed tire category: %v", err)
	}
	if err := db.Create(&rimCategory).Error; err != nil {
		t.Fatalf("seed rim category: %v", err)
	}
	template := productdomain.ProductSpecificationTemplate{
		Name: "Tire template", Slug: "tire-template", IsEnabled: true,
	}
	if err := db.Create(&template).Error; err != nil {
		t.Fatalf("seed template: %v", err)
	}

	createProduct := func(categoryID uint, slug string, name string) {
		categoryIDCopy := categoryID
		item := productdomain.Product{
			ProductCategoryID:              &categoryIDCopy,
			ProductSpecificationTemplateID: &template.ID,
			SKU:                            strings.ToUpper(slug), Name: name, Slug: slug,
			Status: "active", Locale: "en", PriceMinor: 10000,
		}
		if err := db.Create(&item).Error; err != nil {
			t.Fatalf("seed product %s: %v", slug, err)
		}
		if err := db.Create(&productdomain.ProductVariant{
			ProductID: item.ID, SKU: strings.ToUpper(slug) + "-VAR",
			Title: "Default", PriceMinor: 10000, Stock: 1,
			IsDefault: true, IsActive: true,
		}).Error; err != nil {
			t.Fatalf("seed product variant %s: %v", slug, err)
		}
	}

	createProduct(tireCategory.ID, "tire-category-product", "Road tire")
	createProduct(rimCategory.ID, "rim-category-product", "Tire branded rim")

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("locale", "en")
		c.Next()
	})
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	router.GET("/products", handler.ListProducts)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products?product_category=tire&keyword=tire", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected tire category response to return 200, got %d: %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	if !strings.Contains(body, "\"slug\":\"tire-category-product\"") {
		t.Fatalf("expected tire category product in response, got %s", body)
	}
	if strings.Contains(body, "\"slug\":\"rim-category-product\"") {
		t.Fatalf("keyword/template matching bypassed tire category filter: %s", body)
	}
	if !strings.Contains(body, "\"total\":1") {
		t.Fatalf("expected exactly one tire result, got %s", body)
	}
}

func TestListProductsSecondPageDoesNotSkipLookaheadItem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductVariant{},
		&productdomain.ProductDisplayPriceSnapshot{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	baseTime := time.Date(2026, 9, 3, 9, 0, 0, 0, time.UTC)
	for index := 0; index < 7; index++ {
		slug := "catalog-product-" + strconv.Itoa(index)
		seedPublicProductForHandlerTest(t, db, slug, baseTime.Add(-time.Duration(index)*time.Minute))
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("locale", "en")
		c.Next()
	})
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	router.GET("/products", handler.ListProducts)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products?page=2&page_size=6", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected second product page to return 200, got %d: %s", response.Code, response.Body.String())
	}
	var body struct {
		Data []struct {
			Slug string `json:"slug"`
		} `json:"data"`
		PageSize int  `json:"page_size"`
		HasMore  bool `json:"has_more"`
		Total    int  `json:"total"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode product list response: %v", err)
	}
	if body.PageSize != 6 || body.Total != 7 || body.HasMore {
		t.Fatalf("unexpected pagination metadata: %#v", body)
	}
	if len(body.Data) != 1 || body.Data[0].Slug != "catalog-product-6" {
		t.Fatalf("expected second page to contain the seventh product, got %#v", body.Data)
	}
}

func TestListPublicChatProductsCompactSecondPageDoesNotSkipLookaheadItem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductVariant{},
		&productdomain.ProductDisplayPriceSnapshot{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	baseTime := time.Date(2026, 9, 3, 10, 0, 0, 0, time.UTC)
	for index := 0; index < 7; index++ {
		slug := "chat-product-" + strconv.Itoa(index)
		seedPublicProductForHandlerTest(t, db, slug, baseTime.Add(-time.Duration(index)*time.Minute))
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("locale", "en")
		c.Next()
	})
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	router.GET("/products/chat", handler.ListPublicChatProducts)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/chat?page=2&per_page=6&compact=true", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected chat product page to return 200, got %d: %s", response.Code, response.Body.String())
	}
	var body struct {
		Data []struct {
			Slug string `json:"slug"`
		} `json:"data"`
		PageSize int  `json:"page_size"`
		HasMore  bool `json:"has_more"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode chat product list response: %v", err)
	}
	if body.PageSize != 6 || body.HasMore {
		t.Fatalf("unexpected chat pagination metadata: %#v", body)
	}
	if len(body.Data) != 1 || body.Data[0].Slug != "chat-product-6" {
		t.Fatalf("expected compact chat second page to contain the seventh product, got %#v", body.Data)
	}
}

func TestListPublicChatProductsRejectsRetiredTemplateFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/products/chat", NewHandler(nil).ListPublicChatProducts)

	response := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/products/chat?product_specification_template=rim", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected retired template filter to return 400, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "product specification template filters are retired") {
		t.Fatalf("expected retired template filter error, got %s", response.Body.String())
	}
}

func TestListPublicChatProductsIncludesDisplayCurrencyContextAndTotal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.Product{},
		&productdomain.ProductMedia{},
		&productdomain.ProductVariant{},
		&productdomain.ProductDisplayPriceSnapshot{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	displayPrices := currency.DisplayPriceSnapshotsJSON([]currency.DisplayPriceSnapshot{
		{
			AmountDecimal: "91.50",
			Currency:      "EUR",
			QuoteCurrency: "EUR",
			Rate:          0.915,
			Source:        "direct_rate",
			Converted:     true,
		},
	}, "USD")
	item := productdomain.Product{
		SKU:              "CHAT-EUR",
		Name:             "Chat EUR Product",
		Slug:             "chat-eur-product",
		Status:           "active",
		Locale:           "en",
		Currency:         "USD",
		PriceMinor:       10000,
		DisplayPriceData: displayPrices,
		Variants: []productdomain.ProductVariant{
			{
				SKU:              "CHAT-EUR-VAR",
				Title:            "Default",
				Currency:         "USD",
				PriceMinor:       10000,
				DisplayPriceData: displayPrices,
				Stock:            1,
				IsDefault:        true,
				IsActive:         true,
			},
		},
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("seed chat product: %v", err)
	}
	variantID := item.Variants[0].ID
	if err := db.Create(&productdomain.ProductDisplayPriceSnapshot{
		ScopeKey:  "product:" + strconv.FormatUint(uint64(item.ID), 10),
		ProductID: item.ID, SourceCurrency: "USD", SourcePriceMinor: 10000,
		DisplayPriceData: displayPrices,
	}).Error; err != nil {
		t.Fatalf("seed product display snapshot: %v", err)
	}
	if err := db.Create(&productdomain.ProductDisplayPriceSnapshot{
		ScopeKey:  "variant:" + strconv.FormatUint(uint64(variantID), 10),
		ProductID: item.ID, VariantID: &variantID, SourceCurrency: "USD", SourcePriceMinor: 10000,
		DisplayPriceData: displayPrices,
	}).Error; err != nil {
		t.Fatalf("seed variant display snapshot: %v", err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("locale", "en")
		c.Next()
	})
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	handler.ConfigureStorefrontContext(service.NewStorefrontContextService(nil))
	router.GET("/products/chat", handler.ListPublicChatProducts)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/chat?country=DE&page=1&per_page=5", nil)
	request.Header.Set("X-Display-Currency", "EUR")
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected chat product page to return 200, got %d: %s", response.Code, response.Body.String())
	}
	var body struct {
		Data []struct {
			DisplayPrice *struct {
				AmountDecimal string `json:"amount_decimal"`
				Currency      string `json:"currency"`
			} `json:"display_price"`
			Variants []struct {
				DisplayPrice *struct {
					AmountDecimal string `json:"amount_decimal"`
					Currency      string `json:"currency"`
				} `json:"display_price"`
			} `json:"variants"`
		} `json:"data"`
		Context *struct {
			Currency struct {
				Resolved string `json:"resolved"`
			} `json:"currency"`
		} `json:"context"`
		Page     int  `json:"page"`
		PageSize int  `json:"page_size"`
		Total    int  `json:"total"`
		HasMore  bool `json:"has_more"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode chat product list response: %v", err)
	}
	if body.Page != 1 || body.PageSize != 5 || body.Total != 1 || body.HasMore {
		t.Fatalf("unexpected chat pagination metadata: %#v", body)
	}
	if body.Context == nil || body.Context.Currency.Resolved != "EUR" {
		t.Fatalf("expected resolved EUR context, got %#v", body.Context)
	}
	if len(body.Data) != 1 || body.Data[0].DisplayPrice == nil {
		t.Fatalf("expected product display_price in EUR, got %#v", body.Data)
	}
	if body.Data[0].DisplayPrice.Currency != "EUR" || body.Data[0].DisplayPrice.AmountDecimal != "91.50" {
		t.Fatalf("unexpected product display_price: %#v", body.Data[0].DisplayPrice)
	}
	if len(body.Data[0].Variants) != 1 || body.Data[0].Variants[0].DisplayPrice == nil {
		t.Fatalf("expected variant display_price in EUR, got %#v", body.Data[0].Variants)
	}
}

func TestListCategoriesUsesRequestedLocaleAndFallsBackToDefaultName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&productdomain.ProductCategory{},
		&productdomain.ProductCategoryTranslation{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	category := productdomain.ProductCategory{
		Name:      "Wheel Parts",
		Slug:      "wheel-parts",
		Depth:     1,
		IsEnabled: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("seed category: %v", err)
	}
	if err := db.Create(&productdomain.ProductCategoryTranslation{
		ProductCategoryID: category.ID,
		Locale:            "zh_cn",
		Name:              "轮组部件",
	}).Error; err != nil {
		t.Fatalf("seed category translation: %v", err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("locale", "zh_cn")
		c.Next()
	})
	handler := NewHandler(service.NewProductService(repository.NewProductRepository(db), nil, 0))
	handler.ConfigureProductCategoryService(
		service.NewProductCategoryService(repository.NewProductCategoryRepository(db)),
	)
	router.GET("/products/categories", handler.ListCategories)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/categories", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected categories to return 200, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"name":"轮组部件"`) {
		t.Fatalf("expected translated category name, got %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"route_path":"/zh_cn/shop/wheel-parts"`) {
		t.Fatalf("expected category route_path, got %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"locale":"zh_cn"`) {
		t.Fatalf("expected response locale, got %s", response.Body.String())
	}
}

func seedPublicProductForHandlerTest(t *testing.T, db *gorm.DB, slug string, stamp time.Time) {
	t.Helper()

	item := productdomain.Product{
		SKU:        strings.ToUpper(slug),
		Name:       slug,
		Slug:       slug,
		Status:     "active",
		Locale:     "en",
		PriceMinor: 10000,
		CreatedAt:  stamp,
		UpdatedAt:  stamp,
		Variants: []productdomain.ProductVariant{
			{
				SKU:        strings.ToUpper(slug) + "-VAR",
				Title:      "Default",
				PriceMinor: 10000,
				Stock:      1,
				IsDefault:  true,
				IsActive:   true,
			},
		},
	}
	if err := db.Create(&item).Error; err != nil {
		t.Fatalf("seed product %s: %v", slug, err)
	}
}
