package service

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrProductRidingUseNotFound   = errors.New("product riding use not found")
	ErrProductRidingUseInvalid    = errors.New("product riding use is invalid")
	ErrProductRidingUseCodeExists = errors.New("product riding use code already exists")
)

type ProductRidingUseCatalogInput struct {
	Code      string
	NameZh    string
	NameEn    string
	IsEnabled bool
	SortOrder int
}

type ProductRidingUseCatalogService struct {
	repo      *repository.ProductRidingUseRepository
	htmlCache *StorefrontHTMLCacheInvalidator
}

var productRidingUseCatalogCodePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func NewProductRidingUseCatalogService(repo *repository.ProductRidingUseRepository) *ProductRidingUseCatalogService {
	return &ProductRidingUseCatalogService{repo: repo}
}

func (s *ProductRidingUseCatalogService) SetStorefrontHTMLCacheInvalidator(invalidator *StorefrontHTMLCacheInvalidator) {
	if s == nil {
		return
	}
	s.htmlCache = invalidator
}

func (s *ProductRidingUseCatalogService) List(includeDisabled bool) ([]product.ProductRidingUse, error) {
	return s.repo.List(includeDisabled)
}

func (s *ProductRidingUseCatalogService) Create(input ProductRidingUseCatalogInput) (*product.ProductRidingUse, error) {
	item, err := normalizeProductRidingUseCatalogInput(input)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.FindByCode(item.Code); err == nil {
		return nil, ErrProductRidingUseCodeExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := s.repo.Create(item); err != nil {
		if _, lookupErr := s.repo.FindByCode(item.Code); lookupErr == nil {
			return nil, ErrProductRidingUseCodeExists
		}
		return nil, err
	}
	s.purgeStorefrontHTML("product riding-use create")
	return s.repo.FindByID(item.ID)
}

func (s *ProductRidingUseCatalogService) Update(id uint, input ProductRidingUseCatalogInput) (*product.ProductRidingUse, error) {
	existing, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductRidingUseNotFound
	}
	if err != nil {
		return nil, err
	}
	item, err := normalizeProductRidingUseCatalogInput(input)
	if err != nil {
		return nil, err
	}
	if item.Code != existing.Code {
		return nil, fmt.Errorf("%w: code cannot be changed after creation", ErrProductRidingUseInvalid)
	}
	item.ID = existing.ID
	item.CreatedAt = existing.CreatedAt
	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	s.purgeStorefrontHTML("product riding-use update")
	return s.repo.FindByID(id)
}

func (s *ProductRidingUseCatalogService) purgeStorefrontHTML(reason string) {
	if s != nil && s.htmlCache != nil {
		s.htmlCache.PurgeAllAsync(reason)
	}
}

func normalizeProductRidingUseCatalogInput(input ProductRidingUseCatalogInput) (*product.ProductRidingUse, error) {
	code := strings.TrimSpace(input.Code)
	nameZh := strings.TrimSpace(input.NameZh)
	nameEn := strings.TrimSpace(input.NameEn)
	if !productRidingUseCatalogCodePattern.MatchString(code) || len(code) > 80 || utf8.RuneCountInString(nameZh) > 120 || utf8.RuneCountInString(nameEn) > 120 || nameZh == "" || nameEn == "" || input.SortOrder < 0 {
		return nil, fmt.Errorf("%w: enter a stable code, Chinese and English names, and a non-negative sort order", ErrProductRidingUseInvalid)
	}
	return &product.ProductRidingUse{
		Code:      code,
		NameZh:    nameZh,
		NameEn:    nameEn,
		IsEnabled: input.IsEnabled,
		SortOrder: input.SortOrder,
	}, nil
}
