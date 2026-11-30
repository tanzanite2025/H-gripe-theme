package product

import (
	"strconv"
	"strings"

	productdomain "commerce-platform/internal/domain/product"
)

func publicHubSpecificationValues(specification *productdomain.HubSpecification, locale string) []PublicProductSpecValue {
	if specification == nil {
		return nil
	}
	rows := make([]PublicProductSpecValue, 0, 12)
	appendRow := func(slug, english, chinese, value, unit string) {
		name, group := english, "Hub specifications"
		if locale == "zh_cn" {
			name, group = chinese, "花鼓规格"
		}
		rows = append(rows, PublicProductSpecValue{Value: value, Definition: &PublicSpecDefinition{Slug: slug, Name: name, Group: group, Unit: unit, FieldType: "text", IsVisible: true}})
	}
	modelName, salesUnit := specification.Model, string(specification.SalesUnit)
	if locale == "zh_cn" {
		switch specification.SalesUnit {
		case productdomain.HubSalesUnitFrontHub:
			salesUnit = "单只前花鼓"
		case productdomain.HubSalesUnitRearHub:
			salesUnit = "单只后花鼓"
		case productdomain.HubSalesUnitHubset:
			salesUnit = "前后花鼓套装"
		}
	}
	appendRow("model", "Model", "型号", modelName, "")
	appendRow("sales_unit", "Sales unit", "销售单位", salesUnit, "")
	if labels := productdomain.ProductRidingUseDisplayLabels(specification.RidingUses, locale); len(labels) > 0 {
		label, group := "Intended riding uses", "Hub specifications"
		if locale == "zh_cn" {
			label, group = "适用骑行用途", "花鼓规格"
		}
		rows = append(rows, PublicProductSpecValue{Value: strings.Join(labels, " / "), Definition: &PublicSpecDefinition{Slug: "riding_uses", Name: label, Group: group, FieldType: "text", IsVisible: true}})
	}
	appendPosition := func(position string, facts *productdomain.HubProductPositionFacts) {
		if facts == nil {
			return
		}
		positionEnglish, positionChinese := "Front hub", "前花鼓"
		if position == "rear_hub" {
			positionEnglish, positionChinese = "Rear hub", "后花鼓"
		}
		if facts.Material != "" {
			appendRow(position+"_material", positionEnglish+" material", positionChinese+"材质", facts.Material, "")
		}
		if facts.BearingType != "" {
			appendRow(position+"_bearing_type", positionEnglish+" bearing", positionChinese+"轴承", facts.BearingType, "")
		}
		if geometry := facts.SpokeFlangeGeometry; geometry != nil {
			format := func(value *float64) string {
				if value == nil {
					return ""
				}
				return strconv.FormatFloat(*value, 'f', -1, 64)
			}
			value := "L: " + format(geometry.LeftFlangeDistanceFromCenterMM) + " / R: " + format(geometry.RightFlangeDistanceFromCenterMM) + " mm; L PCD: " + format(geometry.LeftFlangePCDMM) + " / R PCD: " + format(geometry.RightFlangePCDMM) + " mm"
			nameEnglish, nameChinese := positionEnglish+" spoke flange geometry", positionChinese+"法兰几何"
			appendRow(position+"_spoke_flange_geometry", nameEnglish, nameChinese, value, "")
		}
	}
	appendPosition("front_hub", specification.FrontHub)
	appendPosition("rear_hub", specification.RearHub)
	return rows
}
