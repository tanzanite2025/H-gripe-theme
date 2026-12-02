package admin

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"commerce-platform/internal/domain/product"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestHubCreateGetAndUpdateHTTPRequestsPreserveProductAndSKUSpecifications(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db, _ := createWheelsetHTTPDataFlowTestRouter(t)
	wheelComponents := product.ProductCategory{Name: "Wheel Components", Slug: "wheel-components", Depth: 1, IsEnabled: true}
	require.NoError(t, db.Create(&wheelComponents).Error)
	hubCategory := product.ProductCategory{ParentID: &wheelComponents.ID, Name: "Hubs", Slug: "hub", Depth: 2, IsEnabled: true}
	require.NoError(t, db.Create(&hubCategory).Error)

	createBody, err := json.Marshal(map[string]any{
		"merchant_product_identifier": "HUB-MERCHANT-HTTP-001",
		"product_type":                product.ProductTypeHub,
		"product_category_id":         hubCategory.ID,
		"hub_specification":           map[string]any{"schema_version": 2, "series_name": "Dynamo Series"},
		"name":                        "Dynamo Front Hub H1", "slug": "http-dynamo-front-hub-h1", "currency": "USD", "locale": "en", "status": "active",
		"variants": []map[string]any{{
			"manufacturer_product_identifier": "FRONT-MPN", "standard_product_identifier": "4006381333931", "sku": "HTTP-DYNAMO-H1-12X100-24H", "price_minor": 18500, "stock": 3, "is_default": true, "is_active": true,
			"hub_variant_specification": map[string]any{"schema_version": 3, "sales_unit": "front_hub", "model": "Dynamo H1", "riding_uses": []string{"road", "gravel"}, "front_hub": map[string]any{
				"axle_interface_standard_codes": []string{"front_ta_12x100"},
				"brake_interface":               "center_lock", "spoke_hole_count": 24, "spoke_hole_distribution": "uniform", "spoke_head_style": "j_bend",
			}},
		}},
	})
	require.NoError(t, err)
	createResponse := executeWheelsetHTTPDataFlowRequest(t, router, http.MethodPost, "/products", createBody)
	require.Equal(t, http.StatusCreated, createResponse.Code, createResponse.Body.String())
	created := decodeWheelsetHTTPDataFlowProduct(t, createResponse)
	require.Equal(t, product.ProductTypeHub, created.ProductType)
	require.Equal(t, "Dynamo H1", created.Variants[0].HubVariantSpecification.Model)
	require.Equal(t, []string{"road", "gravel"}, created.Variants[0].HubVariantSpecification.RidingUses)
	require.Len(t, created.Variants, 1)
	require.Equal(t, "center_lock", created.Variants[0].HubVariantSpecification.FrontHub.BrakeInterface)

	productPath := "/products/" + strconv.FormatUint(uint64(created.ID), 10)
	getResponse := executeWheelsetHTTPDataFlowRequest(t, router, http.MethodGet, productPath, nil)
	require.Equal(t, http.StatusOK, getResponse.Code, getResponse.Body.String())
	loaded := decodeWheelsetHTTPDataFlowProduct(t, getResponse)
	require.Equal(t, created.HubSpecification, loaded.HubSpecification)
	require.Equal(t, created.Variants[0].HubVariantSpecification, loaded.Variants[0].HubVariantSpecification)

	updateBody, err := json.Marshal(map[string]any{"hub_specification": map[string]any{"schema_version": 2, "series_name": "Dynamo Revised Series"}})
	require.NoError(t, err)
	updateResponse := executeWheelsetHTTPDataFlowRequest(t, router, http.MethodPut, productPath, updateBody)
	require.Equal(t, http.StatusOK, updateResponse.Code, updateResponse.Body.String())
	updated := decodeWheelsetHTTPDataFlowProduct(t, updateResponse)
	require.Equal(t, "Dynamo Revised Series", updated.HubSpecification.SeriesName)
	require.Equal(t, "FRONT-MPN", updated.Variants[0].ManufacturerProductIdentifier)
	require.Equal(t, "4006381333931", updated.Variants[0].StandardProductIdentifier)
	require.Equal(t, []string{"road", "gravel"}, updated.Variants[0].HubVariantSpecification.RidingUses)

	getResponse = executeWheelsetHTTPDataFlowRequest(t, router, http.MethodGet, productPath, nil)
	require.Equal(t, http.StatusOK, getResponse.Code, getResponse.Body.String())
	loaded = decodeWheelsetHTTPDataFlowProduct(t, getResponse)
	require.Equal(t, "Dynamo Revised Series", loaded.HubSpecification.SeriesName)
	require.Equal(t, []string{"front_ta_12x100"}, loaded.Variants[0].HubVariantSpecification.FrontHub.AxleInterfaceStandardCodes)
}

func TestHubCreateHTTPRequestRejectsUnknownNestedSpecificationFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, db, _ := createWheelsetHTTPDataFlowTestRouter(t)
	wheelComponents := product.ProductCategory{Name: "Wheel Components", Slug: "wheel-components", Depth: 1, IsEnabled: true}
	require.NoError(t, db.Create(&wheelComponents).Error)
	hubCategory := product.ProductCategory{ParentID: &wheelComponents.ID, Name: "Hubs", Slug: "hub", Depth: 2, IsEnabled: true}
	require.NoError(t, db.Create(&hubCategory).Error)
	body := []byte(`{"product_type":"hub","product_category_id":` + strconv.FormatUint(uint64(hubCategory.ID), 10) + `,"hub_specification":{"schema_version":2,"series_name":"Unknown H1"},"variants":[{"hub_variant_specification":{"schema_version":3,"sales_unit":"front_hub","model":"Unknown H1 front","riding_uses":["road"],"front_hub":{"unexpected_engineering_field":"value"}}}],"name":"Unknown hub field","slug":"unknown-hub-field","locale":"en","status":"active"}`)
	response := executeWheelsetHTTPDataFlowRequest(t, router, http.MethodPost, "/products", body)
	require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
}
