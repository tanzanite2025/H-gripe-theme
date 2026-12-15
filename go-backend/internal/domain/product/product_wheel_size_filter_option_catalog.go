package product

import (
	"sort"
	"strconv"
	"strings"
)

// ProductWheelSizeFilterOption groups stored wheel-size values under the label
// shown by the storefront product finder.
type ProductWheelSizeFilterOption struct {
	Key    string   `json:"key"`
	Label  string   `json:"label"`
	Values []string `json:"values"`
}

var wheelsetWheelSizeFilterOptions = []ProductWheelSizeFilterOption{
	{Key: "20", Label: "20″", Values: []string{"20", "20 inch", "20-inch"}},
	{Key: "24", Label: "24″", Values: []string{"24", "24 inch"}},
	{Key: "26", Label: "26″", Values: []string{"26", "26 inch"}},
	{Key: "27.5", Label: "27.5″ / 650B", Values: []string{"27.5", "27.5 inch", "650B"}},
	{Key: "650c", Label: "650C", Values: []string{"650C"}},
	{Key: "29", Label: "29″", Values: []string{"29", "29 inch", "29 in"}},
	{Key: "700c", Label: "700C", Values: []string{"700C", "28", "28 inch", "28-inch"}},
}

// ProductWheelSizeFilterOptions returns a copy so callers cannot mutate the
// shared catalog used by other requests.
func ProductWheelSizeFilterOptions() []ProductWheelSizeFilterOption {
	options := make([]ProductWheelSizeFilterOption, len(wheelsetWheelSizeFilterOptions))
	optionIndexesByKey := make(map[string]int, len(wheelsetWheelSizeFilterOptions))
	for index, option := range wheelsetWheelSizeFilterOptions {
		options[index] = option
		options[index].Values = append([]string(nil), option.Values...)
		optionIndexesByKey[option.Key] = index
	}
	for canonicalWheelSize, definition := range carbonRimWheelSizeDefinitions {
		optionIndex, exists := optionIndexesByKey[definition.FilterOptionKey]
		if exists {
			options[optionIndex].Values = append(options[optionIndex].Values, canonicalWheelSize)
		}
	}
	for index := range options {
		options[index].Values = uniqueSortedWheelSizeFilterValues(options[index].Values)
	}
	return options
}

// ProductBicycleTireWheelSizeFilterOptions adds ETRTO bead-seat-diameter
// aliases to one display option so legacy tire links restore a visible choice.
func ProductBicycleTireWheelSizeFilterOptions() []ProductWheelSizeFilterOption {
	options := ProductWheelSizeFilterOptions()
	beadSeatDiameterValuesByOptionKey := map[string][]string{
		"20":   {"406", "451"},
		"24":   {"507"},
		"26":   {"559"},
		"27.5": {"584"},
		"650c": {"571"},
		"700c": {"622"},
	}
	for index := range options {
		options[index].Values = uniqueSortedWheelSizeFilterValues(append(
			options[index].Values,
			beadSeatDiameterValuesByOptionKey[options[index].Key]...,
		))
	}
	return options
}

func BicycleTireWheelDiameterFilterValues(wheelSizeValues []string) []string {
	diametersByWheelSizeValue := make(map[string][]string)
	for _, option := range ProductWheelSizeFilterOptions() {
		for _, definition := range carbonRimWheelSizeDefinitions {
			if definition.FilterOptionKey != option.Key {
				continue
			}
			diameter := strconv.FormatFloat(definition.BeadSeatDiameterMM, 'f', -1, 64)
			for _, value := range option.Values {
				key := strings.ToLower(strings.TrimSpace(value))
				diametersByWheelSizeValue[key] = append(diametersByWheelSizeValue[key], diameter)
			}
		}
	}
	diameters := make([]string, 0, len(wheelSizeValues))
	for _, value := range wheelSizeValues {
		key := strings.ToLower(strings.TrimSpace(value))
		if diameter, err := strconv.Atoi(key); err == nil && diameter >= 100 && diameter <= 999 {
			diameters = append(diameters, key)
		}
		diameters = append(diameters, diametersByWheelSizeValue[key]...)
	}
	return uniqueSortedWheelSizeFilterValues(diameters)
}

func uniqueSortedWheelSizeFilterValues(values []string) []string {
	uniqueValues := make(map[string]struct{}, len(values))
	for _, value := range values {
		uniqueValues[value] = struct{}{}
	}
	sortedValues := make([]string, 0, len(uniqueValues))
	for value := range uniqueValues {
		sortedValues = append(sortedValues, value)
	}
	sort.Strings(sortedValues)
	return sortedValues
}
