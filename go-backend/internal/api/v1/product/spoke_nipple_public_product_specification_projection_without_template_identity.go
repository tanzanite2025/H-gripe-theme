package product

import (
	"fmt"
	"strconv"
	"strings"

	productdomain "commerce-platform/internal/domain/product"
)

func publicSpokeNippleProductSpecificationValues(specification *productdomain.SpokeNippleProductSpecification, locale string) []PublicProductSpecValue {
	if specification == nil {
		return nil
	}
	rows := make([]PublicProductSpecValue, 0, 20)
	appendRow := func(slug, english, chinese, value, unit string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		name, group := english, "Spoke nipple specifications"
		if locale == "zh_cn" {
			name, group = chinese, "辐条帽规格"
		}
		rows = append(rows, PublicProductSpecValue{
			Value: value,
			Definition: &PublicSpecDefinition{
				Slug: slug, Name: name, Group: group, Unit: unit,
				FieldType: "text", IsVisible: true,
			},
		})
	}
	appendRow("model_name", "Model", "型号", specification.ModelName, "")
	appendRow("manufacturer_family", "Manufacturer family", "制造商系列", specification.ManufacturerFamily, "")
	appendRow("material", "Material", "材质", specification.Material, "")
	appendRow("thread_standard", "Thread standard", "螺纹规格", specification.ThreadStandard, "")
	rimNipplePosition := ""
	if specification.RimNipplePosition == productdomain.SpokeNippleRimNipplePositionInternal {
		rimNipplePosition = "内置式"
		if locale != "zh_cn" {
			rimNipplePosition = "Internal"
		}
	} else if specification.RimNipplePosition == productdomain.SpokeNippleRimNipplePositionExternal {
		rimNipplePosition = "外置式"
		if locale != "zh_cn" {
			rimNipplePosition = "External"
		}
	}
	appendRow("rim_nipple_position", "Rim nipple position", "轮圈适配方式", rimNipplePosition, "")
	antiLooseningMethod := ""
	switch specification.AntiLooseningMethod {
	case productdomain.SpokeNippleAntiLooseningMethodNone:
		antiLooseningMethod = "No anti-loosening feature (manufacturer specified)"
		if locale == "zh_cn" {
			antiLooseningMethod = "无防松功能（制造商明确说明）"
		}
	case productdomain.SpokeNippleAntiLooseningMethodMechanicalSelfLocking:
		antiLooseningMethod = "Mechanical self-locking design"
		if locale == "zh_cn" {
			antiLooseningMethod = "机械式自锁结构"
		}
	case productdomain.SpokeNippleAntiLooseningMethodThreadLockingTreatment:
		antiLooseningMethod = "Thread locking treatment"
		if locale == "zh_cn" {
			antiLooseningMethod = "螺纹锁固处理"
		}
	case productdomain.SpokeNippleAntiLooseningMethodManufacturerSpecific:
		antiLooseningMethod = "Manufacturer-specific anti-loosening system"
		if locale == "zh_cn" {
			antiLooseningMethod = "制造商专有防松系统"
		}
	}
	appendRow("anti_loosening_method", "Anti-loosening method", "防松方式", antiLooseningMethod, "")
	appendRow("head_type", "Head type", "帽头类型", specification.HeadType, "")
	appendRow("coating", "Coating", "表面处理", specification.Coating, "")
	appendRow("manufacturer_description", "Manufacturer description", "制造商说明", specification.ManufacturerDescription, "")
	if specification.HeadDiameterMM != nil {
		appendRow("head_diameter_mm", "Head diameter", "帽头直径", strconv.FormatFloat(*specification.HeadDiameterMM, 'f', -1, 64), "mm")
	}
	for _, gauge := range specification.CompatibleSpokeGauges {
		appendRow("compatible_spoke_gauge", "Compatible spoke gauge", "适配辐条线规", gauge, "")
	}
	for index, length := range specification.LengthOptionsMM {
		appendRow(fmt.Sprintf("length-option-%d-mm", index+1), "Available nipple length", "可选辐条帽长度", strconv.FormatFloat(length, 'f', -1, 64), "mm")
	}
	for _, value := range specification.ColorOptions {
		appendRow("color-option", "Color option", "颜色选项", value, "")
	}
	for _, value := range specification.ManufacturerOptions {
		appendRow("manufacturer-option", "Manufacturer option", "制造商选项", value, "")
	}
	for _, value := range specification.ManufacturerClaims {
		appendRow("manufacturer-claim", "Manufacturer claim", "制造商宣称", value, "")
	}
	return rows
}
