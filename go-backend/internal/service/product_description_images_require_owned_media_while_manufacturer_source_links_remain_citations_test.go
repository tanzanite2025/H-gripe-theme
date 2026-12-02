package service

import (
	"fmt"
	"testing"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/product"
	"github.com/stretchr/testify/require"
)

func TestProductDescriptionImagesRejectExternalSourcesAtomicallyOnCreateAndUpdate(t *testing.T) {
	for _, useManager := range []bool{false, true} {
		for _, field := range []string{"description", "short_description"} {
			t.Run(fmt.Sprintf("application manager=%t/%s", useManager, field), func(t *testing.T) {
				db, products, _ := createProductMediaTransactionalBindingTestServices(t, useManager)
				markup := `<p>Our product</p><img src="https://manufacturer.example.invalid/chart.png">`
				input := createProductInputForTransactionalMediaBindingTest()
				if field == "description" {
					input.Description = markup
				} else {
					input.ShortDesc = markup
				}
				_, err := products.CreateAdminProduct(input)
				require.ErrorIs(t, err, ErrProductMediaInvalid)
				for _, model := range []any{&product.Product{}, &product.ProductMedia{}, &outbox.Event{}} {
					var count int64
					require.NoError(t, db.Model(model).Count(&count).Error)
					require.Zero(t, count)
				}
				created, err := products.CreateAdminProduct(createProductInputForTransactionalMediaBindingTest())
				require.NoError(t, err)
				var originalEvents int64
				require.NoError(t, db.Model(&outbox.Event{}).Count(&originalEvents).Error)
				update := ProductUpdateInput{}
				if field == "description" {
					update.Description = &markup
				} else {
					update.ShortDesc = &markup
				}
				_, err = products.UpdateAdminProduct(created.ID, update)
				require.ErrorIs(t, err, ErrProductMediaInvalid)
				var stored product.Product
				require.NoError(t, db.First(&stored, created.ID).Error)
				require.Equal(t, created.Description, stored.Description)
				require.Equal(t, created.ShortDesc, stored.ShortDesc)
				var finalEvents int64
				require.NoError(t, db.Model(&outbox.Event{}).Count(&finalEvents).Error)
				require.Equal(t, originalEvents, finalEvents)
			})
		}
	}
}

func TestProductManufacturerChartHyperlinksRemainEvidenceAndOwnedDescriptionImagesCanBeSelected(t *testing.T) {
	db, products, _ := createProductMediaTransactionalBindingTestServices(t, false)
	asset := createRegisteredPublicImageForProductMediaBindingTest(t, db, "catalog/our-own-spoke.png")
	input := createProductInputForTransactionalMediaBindingTest()
	input.Description = `<p>Specification evidence: <a href="https://manufacturer.example.invalid/chart.png">Manufacturer chart</a></p><img src="/uploads/` + asset.StorageKey + `">`
	created, err := products.CreateAdminProduct(input)
	require.NoError(t, err)
	require.Contains(t, created.Description, `href="https://manufacturer.example.invalid/chart.png"`)
	require.Contains(t, created.Description, `src="`+asset.URL+`"`)
}
