package product

import (
	"strconv"
	"strings"

	productdomain "commerce-platform/internal/domain/product"
)

func publicWheelsetSpecificationValues(specification *productdomain.WheelsetSpecification, locale string) []PublicProductSpecValue {
	return publicWheelsetSpecificationValuesWithRidingUseLabels(specification, locale, nil)
}

func publicWheelsetSpecificationValuesWithRidingUseLabels(
	specification *productdomain.WheelsetSpecification,
	locale string,
	ridingUseLabels map[string]string,
) []PublicProductSpecValue {
	if specification == nil {
		return nil
	}

	rows := make([]PublicProductSpecValue, 0, 37)
	appendRow := func(slug, english, chinese, value, unit string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		name, group := english, "Wheelset specifications"
		if locale == "zh_cn" {
			name, group = chinese, "轮组规格"
		}
		rows = append(rows, PublicProductSpecValue{
			Value: value,
			Definition: &PublicSpecDefinition{
				Slug: slug, Name: name, Group: group, Unit: unit,
				FieldType: "text", IsVisible: true,
			},
		})
	}
	appendMeasurement := func(slug, english, chinese string, value *float64, unit string) {
		if value == nil || *value <= 0 {
			return
		}
		appendRow(slug, english, chinese, strconv.FormatFloat(*value, 'f', -1, 64), unit)
	}

	appendWheelRows := func(position, englishPrefix, chinesePrefix string, wheel productdomain.WheelsetProductWheelSpecification, includeFreehub bool) {
		appendRow(position+"-wheel-size", englishPrefix+" wheel size", chinesePrefix+"轮轮径", wheel.WheelSize, "")
		if wheel.SpokeHoleCount > 0 {
			appendRow(position+"-spoke-hole-count", englishPrefix+" spoke hole count", chinesePrefix+"轮辐条孔数", strconv.Itoa(wheel.SpokeHoleCount), "holes")
		}
		appendRow(position+"-left-side-lacing-pattern", englishPrefix+" left-side lacing pattern", chinesePrefix+"轮左侧辐条编法", wheel.LeftSideLacingPattern, "")
		appendRow(position+"-right-side-lacing-pattern", englishPrefix+" right-side lacing pattern", chinesePrefix+"轮右侧辐条编法", wheel.RightSideLacingPattern, "")
		appendMeasurement(position+"-bead-seat-diameter", englishPrefix+" bead seat diameter (BSD)", chinesePrefix+"轮 BSD", wheel.BeadSeatDiameterMM, "mm")
		appendRow(position+"-rim-material", englishPrefix+" rim material", chinesePrefix+"轮车圈材质", wheel.RimMaterial, "")
		appendRow(position+"-hub-material", englishPrefix+" hub material", chinesePrefix+"轮花鼓材质", wheel.HubMaterial, "")
		appendRow(position+"-spoke-material", englishPrefix+" spoke material", chinesePrefix+"轮辐条材质", wheel.SpokeMaterial, "")
		appendRow(position+"-brake-interface", englishPrefix+" brake interface", chinesePrefix+"轮制动接口", wheel.BrakeInterface, "")
		appendRow(position+"-rim-profile", englishPrefix+" rim profile", chinesePrefix+"轮胎圈结构", wheel.RimProfile, "")
		appendRow(position+"-tire-system", englishPrefix+" tire system", chinesePrefix+"轮轮胎系统", wheel.TireSystem, "")
		appendMeasurement(position+"-rim-depth", englishPrefix+" rim depth", chinesePrefix+"轮框高", wheel.RimDepthMM, "mm")
		appendMeasurement(position+"-rim-internal-width", englishPrefix+" rim internal width", chinesePrefix+"轮内宽", wheel.RimInternalWidthMM, "mm")
		appendMeasurement(position+"-rim-external-width", englishPrefix+" rim external width", chinesePrefix+"轮外宽", wheel.RimExternalWidthMM, "mm")
		if includeFreehub {
			appendRow("rear-freehub-body", "Rear freehub body", "后轮塔基", wheel.FreehubBody, "")
		}
		appendRow(position+"-spoke-type", englishPrefix+" spoke type", chinesePrefix+"轮辐条类型", wheel.SpokeType, "")
		appendMeasurement(position+"-weight", englishPrefix+" wheel weight", chinesePrefix+"轮重量", wheel.WeightG, "g")
		appendMeasurement(position+"-maximum-tire-pressure", englishPrefix+" maximum tire pressure", chinesePrefix+"轮最大胎压", wheel.MaxTirePressureBar, "bar")
	}

	appendWheelRows("front", "Front", "前", specification.FrontWheel, false)
	appendWheelRows("rear", "Rear", "后", specification.RearWheel, true)
	appendRow(
		"rear-hub-drive-mechanism",
		"Rear hub drive mechanism",
		"后花鼓驱动啮合结构",
		localizedWheelsetRearHubDriveMechanismName(string(specification.RearHubDriveMechanism), locale),
		"",
	)
	if labels := productRidingUseDisplayLabels(specification.RidingUses, locale, ridingUseLabels); len(labels) > 0 {
		appendRow("riding-uses", "Intended riding uses", "适用骑行场景", strings.Join(labels, " / "), "")
	}
	appendMeasurement("net-weight", "Wheelset net weight", "整组净重", specification.NetWeightG, "g")
	appendMeasurement("maximum-system-weight", "Maximum system weight", "最大系统重量", specification.MaxSystemWeightKG, "kg")
	if len(specification.Certifications) > 0 {
		appendRow("certifications", "Certifications", "认证", strings.Join(specification.Certifications, ", "), "")
	}
	return rows
}

func localizedWheelsetRearHubDriveMechanismName(value, locale string) string {
	chineseNames := map[string]string{
		string(productdomain.WheelsetRearHubDriveMechanismPawl):        "棘爪式",
		string(productdomain.WheelsetRearHubDriveMechanismRatchetRing): "齿环棘轮式",
		string(productdomain.WheelsetRearHubDriveMechanismSpragClutch): "Sprag 楔块离合式",
		string(productdomain.WheelsetRearHubDriveMechanismOther):       "其他结构",
	}
	englishNames := map[string]string{
		string(productdomain.WheelsetRearHubDriveMechanismPawl):        "Pawl",
		string(productdomain.WheelsetRearHubDriveMechanismRatchetRing): "Ratchet ring",
		string(productdomain.WheelsetRearHubDriveMechanismSpragClutch): "Sprag clutch",
		string(productdomain.WheelsetRearHubDriveMechanismOther):       "Other",
	}
	names := englishNames
	if locale == "zh_cn" {
		names = chineseNames
	}
	return names[value]
}
