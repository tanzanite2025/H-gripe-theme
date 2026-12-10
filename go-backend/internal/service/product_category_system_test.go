package service

import (
	"errors"
	"testing"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newProductCategoryProtectionTestService(t *testing.T) (*ProductCategoryService, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&product.ProductCategory{},
		&product.ProductCategoryTranslation{},
	); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	return NewProductCategoryService(repository.NewProductCategoryRepository(db)), db
}

func TestProductCategoryDeleteProtectsWheelsetSystemCategory(t *testing.T) {
	service, db := newProductCategoryProtectionTestService(t)
	category := product.ProductCategory{
		Name:      "Wheelsets",
		Slug:      SystemProductCategoryWheelsetSlug,
		Depth:     1,
		IsEnabled: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}

	err := service.Delete(category.ID)
	if !errors.Is(err, ErrProductCategorySystemProtected) {
		t.Fatalf("expected protected category error, got %v", err)
	}
}

func TestProductCategoryUpdateProtectsWheelsetIdentityAndKeepsTheTreeEditable(t *testing.T) {
	service, db := newProductCategoryProtectionTestService(t)
	parent := product.ProductCategory{
		Name:      "Wheels",
		Slug:      "wheels",
		Depth:     1,
		IsEnabled: true,
	}
	if err := db.Create(&parent).Error; err != nil {
		t.Fatalf("create parent category: %v", err)
	}
	category := product.ProductCategory{
		Name:      "Wheelsets",
		Slug:      SystemProductCategoryWheelsetSlug,
		Depth:     1,
		IsEnabled: true,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}

	updated, err := service.Update(category.ID, ProductCategoryInput{
		ParentID:  &parent.ID,
		Name:      "Wheelsets",
		Slug:      SystemProductCategoryWheelsetSlug,
		IsEnabled: true,
	})
	if err != nil {
		t.Fatalf("expected protected wheelset category to move within the tree, got %v", err)
	}
	if updated.ParentID == nil || *updated.ParentID != parent.ID || updated.Depth != 2 {
		t.Fatalf("expected protected category to move under parent with depth 2, got parent=%v depth=%d", updated.ParentID, updated.Depth)
	}

	_, err = service.Update(category.ID, ProductCategoryInput{
		Name:      "Wheelsets",
		Slug:      "custom-wheelsets",
		IsEnabled: true,
	})
	if !errors.Is(err, ErrProductCategorySystemProtected) {
		t.Fatalf("expected protected category error for slug change, got %v", err)
	}

	_, err = service.Update(category.ID, ProductCategoryInput{
		Name:      "Wheelsets",
		Slug:      SystemProductCategoryWheelsetSlug,
		IsEnabled: false,
	})
	if !errors.Is(err, ErrProductCategorySystemProtected) {
		t.Fatalf("expected protected category error for disabling, got %v", err)
	}
}

func TestProductCategoryUpdateAllowsSystemTreePositionChangesAndProtectsIdentity(t *testing.T) {
	service, db := newProductCategoryProtectionTestService(t)
	root := product.ProductCategory{
		Name:      "Wheel Components",
		Slug:      SystemProductCategoryWheelComponentsSlug,
		Depth:     1,
		IsEnabled: true,
	}
	if err := db.Create(&root).Error; err != nil {
		t.Fatalf("create root category: %v", err)
	}
	tire := product.ProductCategory{
		ParentID:  &root.ID,
		Name:      "Tires",
		Slug:      SystemProductCategoryTireSlug,
		Depth:     2,
		IsEnabled: true,
	}
	if err := db.Create(&tire).Error; err != nil {
		t.Fatalf("create tire category: %v", err)
	}
	otherRoot := product.ProductCategory{
		Name:      "Other",
		Slug:      "other",
		Depth:     1,
		IsEnabled: true,
	}
	if err := db.Create(&otherRoot).Error; err != nil {
		t.Fatalf("create other root category: %v", err)
	}

	updatedTire, err := service.Update(tire.ID, ProductCategoryInput{
		ParentID:  &otherRoot.ID,
		Name:      "Tires",
		Slug:      SystemProductCategoryTireSlug,
		IsEnabled: true,
	})
	if err != nil || updatedTire.ParentID == nil || *updatedTire.ParentID != otherRoot.ID || updatedTire.Depth != 2 {
		t.Fatalf("expected tire category to move under the selected root, result=%+v err=%v", updatedTire, err)
	}

	updatedRoot, err := service.Update(root.ID, ProductCategoryInput{
		ParentID:  &otherRoot.ID,
		Name:      "Wheel Components",
		Slug:      SystemProductCategoryWheelComponentsSlug,
		IsEnabled: true,
	})
	if err != nil || updatedRoot.ParentID == nil || *updatedRoot.ParentID != otherRoot.ID || updatedRoot.Depth != 2 {
		t.Fatalf("expected wheel-components category to move under the selected root, result=%+v err=%v", updatedRoot, err)
	}

	_, err = service.Update(root.ID, ProductCategoryInput{
		ParentID:  &otherRoot.ID,
		Name:      "Wheel Components",
		Slug:      "renamed-wheel-components",
		IsEnabled: true,
	})
	if !errors.Is(err, ErrProductCategorySystemProtected) {
		t.Fatalf("expected wheel-components identity protection error, got %v", err)
	}
}

func TestProductCategoryUpdateRejectsSystemCategoryWithInvalidSelectedAncestorPath(t *testing.T) {
	service, db := newProductCategoryProtectionTestService(t)
	currentRoot := product.ProductCategory{Name: "Current", Slug: "current", Depth: 1, IsEnabled: true}
	disabledRoot := product.ProductCategory{Name: "Disabled", Slug: "disabled", Depth: 1, IsEnabled: false}
	wrongDepthParent := product.ProductCategory{Name: "Wrong Depth", Slug: "wrong-depth", Depth: 2, IsEnabled: true}
	for _, category := range []*product.ProductCategory{&currentRoot, &disabledRoot, &wrongDepthParent} {
		if err := db.Create(category).Error; err != nil {
			t.Fatalf("create category %s: %v", category.Slug, err)
		}
	}
	if err := db.Model(&product.ProductCategory{}).Where("id = ?", disabledRoot.ID).Update("is_enabled", false).Error; err != nil {
		t.Fatalf("disable parent category: %v", err)
	}
	systemCategory := product.ProductCategory{
		ParentID:  &currentRoot.ID,
		Name:      "Tires",
		Slug:      SystemProductCategoryTireSlug,
		Depth:     2,
		IsEnabled: true,
	}
	if err := db.Create(&systemCategory).Error; err != nil {
		t.Fatalf("create system category: %v", err)
	}

	for _, parentID := range []*uint{&disabledRoot.ID, &wrongDepthParent.ID} {
		_, err := service.Update(systemCategory.ID, ProductCategoryInput{
			ParentID:  parentID,
			Name:      systemCategory.Name,
			Slug:      systemCategory.Slug,
			IsEnabled: true,
		})
		if !errors.Is(err, ErrProductCategoryInvalid) {
			t.Fatalf("system category update error = %v, want invalid ancestor path", err)
		}
	}

	var stored product.ProductCategory
	if err := db.First(&stored, systemCategory.ID).Error; err != nil {
		t.Fatalf("reload system category: %v", err)
	}
	if stored.ParentID == nil || *stored.ParentID != currentRoot.ID || stored.Depth != 2 {
		t.Fatalf("invalid reparent attempts changed the system category: %+v", stored)
	}
}

func TestProductCategoryUpdateValidatesSystemCategoryPathsAfterAncestorChanges(t *testing.T) {
	service, db := newProductCategoryProtectionTestService(t)
	flagship := product.ProductCategory{Name: "Flagship products", Slug: "flagship-products", Depth: 1, IsEnabled: true}
	otherRoot := product.ProductCategory{Name: "Alternative root", Slug: "alternative-root", Depth: 1, IsEnabled: true}
	disabledRoot := product.ProductCategory{Name: "Disabled root", Slug: "disabled-root", Depth: 1}
	for _, category := range []*product.ProductCategory{&flagship, &otherRoot, &disabledRoot} {
		require.NoError(t, db.Create(category).Error)
	}
	require.NoError(t, db.Model(&disabledRoot).Update("is_enabled", false).Error)
	carbonSpokes := product.ProductCategory{
		Name: "Carbon spokes", Slug: SystemProductCategoryCarbonSpokesSlug, ParentID: &flagship.ID, Depth: 2, IsEnabled: true,
	}
	require.NoError(t, db.Create(&carbonSpokes).Error)

	change := ProductCategoryInput{Name: flagship.Name, Slug: flagship.Slug}
	_, err := service.Update(flagship.ID, change)
	require.ErrorIs(t, err, ErrProductCategoryInvalid)
	require.ErrorContains(t, err, carbonSpokes.Slug)

	change.IsEnabled = true
	change.ParentID = &disabledRoot.ID
	_, err = service.Update(flagship.ID, change)
	require.ErrorIs(t, err, ErrProductCategoryInvalid)

	change.ParentID = &otherRoot.ID
	_, err = service.Update(flagship.ID, change)
	require.NoError(t, err)
	savedSpokes, err := service.GetPublicBySlug(carbonSpokes.Slug, "en")
	require.NoError(t, err)
	require.Equal(t, 3, savedSpokes.Depth)
	require.Equal(t, "/shop/alternative-root/flagship-products/carbon-spokes", savedSpokes.RoutePath)
}

func TestHubSystemCategoryAllowsReparentingAndProtectsIdentityAndEnablement(t *testing.T) {
	service, db := newProductCategoryProtectionTestService(t)
	root := product.ProductCategory{
		Name:      "Wheel Components",
		Slug:      SystemProductCategoryWheelComponentsSlug,
		Depth:     1,
		IsEnabled: true,
	}
	if err := db.Create(&root).Error; err != nil {
		t.Fatalf("create wheel-components category: %v", err)
	}
	hubCategory := product.ProductCategory{
		ParentID:  &root.ID,
		Name:      "Hubs",
		Slug:      SystemProductCategoryHubSlug,
		Depth:     2,
		IsEnabled: true,
	}
	if err := db.Create(&hubCategory).Error; err != nil {
		t.Fatalf("create hub category: %v", err)
	}
	otherRoot := product.ProductCategory{Name: "Other", Slug: "other", Depth: 1, IsEnabled: true}
	if err := db.Create(&otherRoot).Error; err != nil {
		t.Fatalf("create other root category: %v", err)
	}
	updated, err := service.Update(hubCategory.ID, ProductCategoryInput{
		ParentID:  &otherRoot.ID,
		Name:      hubCategory.Name,
		Slug:      hubCategory.Slug,
		IsEnabled: true,
	})
	if err != nil || updated.ParentID == nil || *updated.ParentID != otherRoot.ID {
		t.Fatalf("expected hub category to move under the selected root, result=%+v err=%v", updated, err)
	}

	for _, input := range []ProductCategoryInput{
		{ParentID: &otherRoot.ID, Name: hubCategory.Name, Slug: "hubs-renamed", IsEnabled: true},
		{ParentID: &otherRoot.ID, Name: hubCategory.Name, Slug: hubCategory.Slug, IsEnabled: false},
	} {
		_, err := service.Update(hubCategory.ID, input)
		if !errors.Is(err, ErrProductCategorySystemProtected) {
			t.Fatalf("hub category update error = %v, want system protection", err)
		}
	}
	if err := service.Delete(hubCategory.ID); !errors.Is(err, ErrProductCategorySystemProtected) {
		t.Fatalf("hub category delete error = %v, want system protection", err)
	}
}
