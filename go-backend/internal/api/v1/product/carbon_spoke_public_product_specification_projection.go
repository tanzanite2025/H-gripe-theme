package product

import (
	"strconv"
	"strings"

	productdomain "commerce-platform/internal/domain/product"
)

func publicCarbonSpokeProductSpecificationValues(spec *productdomain.CarbonSpokeProductSpecification, locale string) []PublicProductSpecValue {
	if spec == nil {
		return nil
	}
	chinese := locale == "zh_cn"
	material, group := "Carbon fiber", "Carbon fiber spoke specifications"
	if chinese {
		material, group = "碳纤维", "碳纤维辐条规格"
	}
	rows := make([]PublicProductSpecValue, 0, 16)
	appendRow := func(slug, english, chineseLabel, value, unit string) {
		if value == "" {
			return
		}
		name := english
		if chinese {
			name = chineseLabel
		}
		rows = append(rows, PublicProductSpecValue{
			Value: value,
			Definition: &PublicSpecDefinition{
				Slug: slug, Name: name, Group: group, Unit: unit,
				FieldType: "text", IsVisible: true,
			},
		})
	}
	appendRow("model", "Model", "型号", spec.Model, "")
	appendRow("body_material", "Spoke body material", "条身材质", material, "")
	appendRow("length_mm", "Spoke length", "辐条长度", formatCarbonSpokeSpecificationMeasurement(spec.LengthMM), "mm")
	appendRow("midsection_profile", "Spoke midsection profile", "条身中段截面形状", carbonSpokeMidsectionProfileLabels[spec.MidsectionProfile].forLocale(chinese), "")
	appendRow("body_width_mm", "Midsection width", "中段截面宽度", formatCarbonSpokeSpecificationMeasurement(spec.BodyWidthMM), "mm")
	appendRow("body_thickness_mm", "Midsection thickness", "中段截面厚度", formatCarbonSpokeSpecificationMeasurement(spec.BodyThicknessMM), "mm")
	appendRow("hub_end_interface", "Hub-end interface", "花鼓端接口", spec.HubEndInterface, "")
	appendRow("hub_end_material", "Hub-end fitting material", "花鼓端接头材质", carbonSpokeEndFittingMaterialLabels[spec.HubEndMaterial].forLocale(chinese), "")
	appendRow("hub_end_material_detail", "Hub-end fitting material details", "花鼓端接头材质说明", spec.HubEndMaterialDetail, "")
	appendRow("rim_end_interface", "Rim-end interface", "轮圈端接口", spec.RimEndInterface, "")
	appendRow("rim_end_material", "Rim-end fitting material", "轮圈端接头材质", carbonSpokeEndFittingMaterialLabels[spec.RimEndMaterial].forLocale(chinese), "")
	appendRow("rim_end_material_detail", "Rim-end fitting material details", "轮圈端接头材质说明", spec.RimEndMaterialDetail, "")
	appendRow("hub_compatibility", "Hub compatibility requirement", "花鼓适配要求", carbonSpokeHubCompatibilityLabels[spec.HubCompatibility].forLocale(chinese), "")
	appendRow("hub_compatibility_notes", "Hub compatibility details", "花鼓适配说明", spec.HubCompatibilityNotes, "")
	appendRow("net_weight_grams", "Net weight per spoke", "单支净重", formatCarbonSpokeSpecificationMeasurement(spec.NetWeightGrams), "g")
	appendRow("technical_notes", "Technical notes", "技术说明", spec.TechnicalNotes, "")
	return rows
}

type carbonSpokeSpecificationChoiceLabel struct {
	english string
	chinese string
}

func (label carbonSpokeSpecificationChoiceLabel) forLocale(chinese bool) string {
	if chinese {
		return label.chinese
	}
	return label.english
}

var carbonSpokeEndFittingMaterialLabels = map[productdomain.CarbonSpokeEndFittingMaterial]carbonSpokeSpecificationChoiceLabel{
	productdomain.CarbonSpokeEndFittingMaterialAluminumAlloy:  {"Aluminum alloy", "铝合金"},
	productdomain.CarbonSpokeEndFittingMaterialStainlessSteel: {"Stainless steel", "不锈钢"},
	productdomain.CarbonSpokeEndFittingMaterialAlloySteel:     {"Alloy steel", "合金钢"},
	productdomain.CarbonSpokeEndFittingMaterialTitaniumAlloy:  {"Titanium alloy", "钛合金"},
	productdomain.CarbonSpokeEndFittingMaterialCarbonFiber:    {"Carbon fiber", "碳纤维"},
	productdomain.CarbonSpokeEndFittingMaterialOther:          {"Other material", "其他材质"},
}

var carbonSpokeMidsectionProfileLabels = map[productdomain.CarbonSpokeMidsectionProfile]carbonSpokeSpecificationChoiceLabel{
	productdomain.CarbonSpokeMidsectionProfileBladed: {"Bladed", "扁平截面（气动扁条）"},
	productdomain.CarbonSpokeMidsectionProfileRound:  {"Round", "圆形截面"},
	productdomain.CarbonSpokeMidsectionProfileOval:   {"Oval", "椭圆截面"},
	productdomain.CarbonSpokeMidsectionProfileOther:  {"Other profile", "其他截面"},
}

var carbonSpokeHubCompatibilityLabels = map[productdomain.CarbonSpokeHubCompatibility]carbonSpokeSpecificationChoiceLabel{
	productdomain.CarbonSpokeHubCompatibilityStandardHub:          {"Compatible with standard hubs", "适配常规花鼓"},
	productdomain.CarbonSpokeHubCompatibilityDedicatedHubRequired: {"Dedicated hub required", "需使用专用花鼓"},
}

func formatCarbonSpokeSpecificationMeasurement(value *float64) string {
	if value == nil {
		return ""
	}
	return strconv.FormatFloat(*value, 'f', -1, 64)
}

func carbonSpokeStructuredDataProductIdentifiers(item productdomain.Product) (string, string) {
	gtin := strings.TrimSpace(item.StandardProductIdentifier)
	if !productdomain.IsValidGS1GlobalTradeItemNumber(gtin) {
		gtin = ""
	}
	return strings.TrimSpace(item.ManufacturerProductIdentifier), gtin
}
