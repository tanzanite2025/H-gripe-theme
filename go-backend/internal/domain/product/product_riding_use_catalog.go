package product

import (
	"fmt"
	"strings"
)

type productRidingUseDefinition struct {
	englishLabel string
	chineseLabel string
}

var productRidingUseCatalog = map[string]productRidingUseDefinition{
	"road":                 {englishLabel: "Road cycling", chineseLabel: "公路骑行"},
	"gravel":               {englishLabel: "Gravel cycling", chineseLabel: "Gravel 碎石骑行"},
	"cyclocross":           {englishLabel: "Cyclocross", chineseLabel: "公路越野 CX"},
	"cross-country":        {englishLabel: "Cross-country MTB", chineseLabel: "山地越野 XC"},
	"trail":                {englishLabel: "Trail MTB", chineseLabel: "山地林道 Trail"},
	"enduro":               {englishLabel: "Enduro MTB", chineseLabel: "山地耐力 Enduro"},
	"downhill":             {englishLabel: "Downhill MTB", chineseLabel: "山地下坡 DH"},
	"triathlon-time-trial": {englishLabel: "Triathlon / time trial", chineseLabel: "铁人三项 / 计时赛"},
	"touring-bikepacking":  {englishLabel: "Touring / bikepacking", chineseLabel: "旅行 / Bikepacking"},
	"urban-commuting":      {englishLabel: "Urban commuting", chineseLabel: "城市通勤"},
}

func ProductRidingUseDisplayLabels(ridingUses []string, locale string) []string {
	labels := make([]string, 0, len(ridingUses))
	for _, ridingUse := range ridingUses {
		definition, exists := productRidingUseCatalog[ridingUse]
		if !exists {
			continue
		}
		if locale == "zh_cn" {
			labels = append(labels, definition.chineseLabel)
		} else {
			labels = append(labels, definition.englishLabel)
		}
	}
	return labels
}

func ValidateProductRidingUses(ridingUses []string, requireAtLeastOne bool) error {
	if requireAtLeastOne && len(ridingUses) == 0 {
		return fmt.Errorf("riding_uses requires at least one value")
	}

	seen := make(map[string]struct{}, len(ridingUses))
	for _, ridingUse := range ridingUses {
		if _, exists := productRidingUseCatalog[ridingUse]; !exists {
			return fmt.Errorf("riding_uses contains an unknown riding use")
		}
		if _, exists := seen[ridingUse]; exists {
			return fmt.Errorf("riding_uses cannot contain duplicate values")
		}
		seen[ridingUse] = struct{}{}
	}
	return nil
}

func normalizeProductRidingUses(ridingUses []string) {
	for index := range ridingUses {
		ridingUses[index] = strings.TrimSpace(ridingUses[index])
	}
}
