package service

import (
	"strings"

	"commerce-platform/internal/domain/product"
)

type productCategoryPathLookup func(uint) (product.ProductCategory, bool, error)

func productCategoryPathLookupFromMap(categoriesByID map[uint]product.ProductCategory) productCategoryPathLookup {
	return func(id uint) (product.ProductCategory, bool, error) {
		category, ok := categoriesByID[id]
		return category, ok, nil
	}
}

func resolveProductCategoryAncestorPath(
	start product.ProductCategory,
	lookup productCategoryPathLookup,
	requireEnabled bool,
) ([]product.ProductCategory, string, error) {
	pathFromLeaf := make([]product.ProductCategory, 0, ProductCategoryMaxDepth)
	visited := make(map[uint]struct{}, ProductCategoryMaxDepth)
	current := start

	for len(pathFromLeaf) < ProductCategoryMaxDepth {
		if current.ID == 0 || strings.TrimSpace(current.Slug) == "" || (requireEnabled && !current.IsEnabled) {
			return nil, "category_path_incomplete", nil
		}
		if current.Depth < 1 || current.Depth > ProductCategoryMaxDepth {
			return nil, "category_path_depth_invalid", nil
		}
		if _, exists := visited[current.ID]; exists {
			return nil, "category_cycle", nil
		}
		visited[current.ID] = struct{}{}
		pathFromLeaf = append(pathFromLeaf, current)

		if current.ParentID == nil {
			if current.Depth != 1 {
				return nil, "category_path_depth_invalid", nil
			}
			break
		}
		if lookup == nil {
			return nil, "category_path_incomplete", nil
		}

		parent, found, err := lookup(*current.ParentID)
		if err != nil {
			return nil, "", err
		}
		if !found {
			return nil, "category_path_incomplete", nil
		}
		if current.Depth != parent.Depth+1 {
			return nil, "category_path_depth_invalid", nil
		}
		current = parent
	}

	if pathFromLeaf[len(pathFromLeaf)-1].ParentID != nil {
		if _, exists := visited[*pathFromLeaf[len(pathFromLeaf)-1].ParentID]; exists {
			return nil, "category_cycle", nil
		}
		return nil, "category_path_too_deep", nil
	}

	for left, right := 0, len(pathFromLeaf)-1; left < right; left, right = left+1, right-1 {
		pathFromLeaf[left], pathFromLeaf[right] = pathFromLeaf[right], pathFromLeaf[left]
	}
	return pathFromLeaf, "", nil
}

func productCategoryAncestorPathIsEnabled(
	category product.ProductCategory,
	lookup productCategoryPathLookup,
) bool {
	path, reason, err := resolveProductCategoryAncestorPath(category, lookup, false)
	if err != nil || reason != "" {
		return false
	}

	for _, pathCategory := range path {
		if !pathCategory.IsEnabled {
			return false
		}
	}
	return true
}
