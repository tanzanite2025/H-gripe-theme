package localbackup

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProductCatalogSpokeSourceCitationsDoNotRequireImagesInSingleOrCombinedModuleBackups(t *testing.T) {
	cfg := createIndependentRecoveryTestConfiguration(t)
	const citation = "https://manufacturer.example.invalid/model-chart.png"
	row := json.RawMessage(`{"id":1,"description":"","short_description":"","spoke_specification":{"schema_version":1,"model_name":"Example spoke","source_urls":["` + citation + `","https://manufacturer.example.invalid/model-sheet.pdf"]}}`)
	snapshot := productCatalogModuleSnapshot{Tables: map[string]businessModuleCompleteTableSnapshot{
		"products": {Rows: []json.RawMessage{row}},
	}}
	before, err := json.Marshal(snapshot)
	require.NoError(t, err)
	references, err := cfg.collectProductCatalogMediaReferences(snapshot)
	require.NoError(t, err)
	require.Empty(t, references, "manufacturer citations are evidence links, not display images")
	paths, err := cfg.collectProductCatalogPackagePathsWithoutReadingLiveFiles(snapshot)
	require.NoError(t, err)
	require.Empty(t, paths)
	cfg.PublicOrigins = []string{"https://shop.example.invalid"}
	registeredSiteCitation := json.RawMessage(`{"id":1,"description":"","short_description":"","spoke_specification":{"schema_version":1,"model_name":"Example spoke","source_urls":["https://shop.example.invalid/uploads/products/manufacturer-model-chart.png"]}}`)
	combined := selectedBusinessModuleCompleteSnapshot{Tables: map[string]businessModuleCompleteTableSnapshot{
		"products": {Rows: []json.RawMessage{registeredSiteCitation}},
	}}
	combinedPaths, err := cfg.collectSelectedBusinessModuleRequiredFilePaths(combined)
	require.NoError(t, err)
	require.Empty(t, combinedPaths)
	after, err := json.Marshal(snapshot)
	require.NoError(t, err)
	require.Equal(t, before, after, "the complete backup snapshot must retain every source citation")
}

func TestProductCatalogSpokeCitationsCannotExemptActualDisplayMediaFromLocalFileRequirements(t *testing.T) {
	cfg := createIndependentRecoveryTestConfiguration(t)
	const externalImage = "https://manufacturer.example.invalid/model-chart.png"
	for _, placement := range []struct {
		name        string
		description string
		mediaURL    string
	}{
		{name: "product_media", mediaURL: externalImage},
		{name: "rich_text_image", description: `<img src="` + externalImage + `">`},
	} {
		t.Run(placement.name, func(t *testing.T) {
			row, err := json.Marshal(map[string]any{
				"id": 1, "description": placement.description, "short_description": "",
				"spoke_specification": map[string]any{"schema_version": 1, "model_name": "Example spoke", "source_urls": []string{externalImage}},
			})
			require.NoError(t, err)
			snapshot := productCatalogModuleSnapshot{Tables: map[string]businessModuleCompleteTableSnapshot{
				"products": {Rows: []json.RawMessage{row}},
			}}
			if placement.mediaURL != "" {
				media, err := json.Marshal(map[string]any{"id": 2, "product_id": 1, "url": placement.mediaURL})
				require.NoError(t, err)
				snapshot.Tables["product_media"] = businessModuleCompleteTableSnapshot{Rows: []json.RawMessage{media}}
			}
			_, err = cfg.collectProductCatalogPackagePathsWithoutReadingLiveFiles(snapshot)
			require.ErrorContains(t, err, "remote product images must be registered and stored locally before backup")
		})
	}

	snapshot := productCatalogModuleSnapshot{Tables: map[string]businessModuleCompleteTableSnapshot{
		"products":      {Rows: []json.RawMessage{json.RawMessage(`{"id":1,"description":"","short_description":"","spoke_specification":{"schema_version":1,"model_name":"Example spoke","source_urls":["` + externalImage + `"]}}`)}},
		"product_media": {Rows: []json.RawMessage{json.RawMessage(`{"id":2,"product_id":1,"url":"/uploads/products/our-own-spoke.webp"}`)}},
	}}
	paths, err := cfg.collectProductCatalogPackagePathsWithoutReadingLiveFiles(snapshot)
	require.NoError(t, err)
	require.Equal(t, map[string]bool{"media/uploads/products/our-own-spoke.webp": true}, paths)
}
