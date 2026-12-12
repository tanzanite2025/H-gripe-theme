package product

import (
	"fmt"
	"regexp"
	"strings"
)

var productRidingUseCodePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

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
	"all-mountain":         {englishLabel: "All-mountain MTB", chineseLabel: "山地全能 AM"},
	"enduro":               {englishLabel: "Enduro MTB", chineseLabel: "山地耐力 Enduro"},
	"downhill":             {englishLabel: "Downhill MTB", chineseLabel: "山地下坡 DH"},
	"triathlon-time-trial": {englishLabel: "Triathlon / time trial", chineseLabel: "铁人三项 / 计时赛"},
	"track":                {englishLabel: "Track cycling", chineseLabel: "场地骑行"},
	"touring-bikepacking":  {englishLabel: "Touring / bikepacking", chineseLabel: "旅行 / Bikepacking"},
	"urban-commuting":      {englishLabel: "Urban commuting", chineseLabel: "城市通勤"},
	"folding-bike":         {englishLabel: "Folding bike", chineseLabel: "折叠车骑行"},
	"snow":                 {englishLabel: "Snow cycling", chineseLabel: "雪地骑行"},
	"fat-bike":             {englishLabel: "Fat biking", chineseLabel: "胖胎骑行"},
	"bmx":                  {englishLabel: "BMX", chineseLabel: "BMX 小轮车"},
	"dirt-jump":            {englishLabel: "Dirt jumping", chineseLabel: "土坡跳跃"},
	"trials":               {englishLabel: "Trials", chineseLabel: "攀爬 / 竞速攀爬"},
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

// ValidateProductRidingUseCodes validates the stable code shape and duplicate
// rules. Product services separately validate codes against the enabled
// database catalog so administrators can add new riding uses without a code
// deployment.
func ValidateProductRidingUseCodes(ridingUses []string, requireAtLeastOne bool) error {
	if requireAtLeastOne && len(ridingUses) == 0 {
		return fmt.Errorf("riding_uses requires at least one value")
	}

	seen := make(map[string]struct{}, len(ridingUses))
	for _, ridingUse := range ridingUses {
		if !productRidingUseCodePattern.MatchString(ridingUse) {
			return fmt.Errorf("riding_uses contains an invalid code")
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
