package product

import productdomain "commerce-platform/internal/domain/product"

func publicHubSpecificationValues(specification *productdomain.HubSpecification, locale string) []PublicProductSpecValue {
	if specification == nil {
		return nil
	}
	name, group := "Series", "Hub specifications"
	if locale == "zh_cn" {
		name, group = "系列 / 共用型号", "花鼓规格"
	}
	return []PublicProductSpecValue{{Value: specification.SeriesName, Definition: &PublicSpecDefinition{Slug: "series_name", Name: name, Group: group, FieldType: "text", IsVisible: true}}}
}
