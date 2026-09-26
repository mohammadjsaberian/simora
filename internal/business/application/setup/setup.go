package setup

import (
	"context"
	"strings"

	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (s *Service) GetProfile(ctx context.Context, req GetProfileRequest) (*entity.Business, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	return s.businessService.GetByTenantID(ctx, req.TenantID)
}

func (s *Service) Complete(ctx context.Context, req CompleteRequest) (*entity.Business, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	business, err := s.businessService.GetByTenantID(ctx, req.TenantID)
	if richerror.IsNotFound(err) {
		business = businessFromRequest(req)
		err = s.businessService.Create(ctx, business)
		if richerror.IsAlreadyExists(err) {
			business, err = s.businessService.GetByTenantID(ctx, req.TenantID)
		}
	}
	if err != nil {
		return nil, err
	}

	applySetup(business, req)
	business.SetupCompleted = false
	if err := s.businessService.Update(ctx, business); err != nil {
		return nil, err
	}
	if err := s.ensureCategoryTemplates(ctx, business); err != nil {
		return nil, err
	}
	business.SetupCompleted = true
	if err := s.businessService.Update(ctx, business); err != nil {
		return nil, err
	}
	return business, nil
}

func businessFromRequest(req CompleteRequest) *entity.Business {
	typeValue, subtype := mapKind(req.Kind)
	country := req.Country
	return &entity.Business{
		TenantID: req.TenantID, Name: req.Name, BusinessType: typeValue,
		BusinessSubtype: subtype, Country: &country, Currency: req.Currency,
		Granularity: entity.OfferingGranularityCategory,
		Timezone:    req.Timezone, SetupCompleted: false,
	}
}

func applySetup(business *entity.Business, req CompleteRequest) {
	typeValue, subtype := mapKind(req.Kind)
	country := req.Country
	business.Name = req.Name
	business.BusinessType = typeValue
	business.BusinessSubtype = subtype
	business.Country = &country
	business.Currency = req.Currency
	business.Timezone = req.Timezone
	business.SetupCompleted = true
}

func mapKind(kind entity.BusinessKind) (entity.BusinessType, *string) {
	subtype := string(kind)
	switch kind {
	case entity.BusinessKindRestaurant, entity.BusinessKindCafe:
		return entity.BusinessTypeFoodAndBeverage, &subtype
	case entity.BusinessKindRetail:
		return entity.BusinessTypeRetail, nil
	case entity.BusinessKindManufacturing:
		return entity.BusinessTypeManufacturing, nil
	default:
		return entity.BusinessTypeOther, nil
	}
}

func (s *Service) ensureCategoryTemplates(ctx context.Context, business *entity.Business) error {
	existing, err := s.categoryService.GetByBusinessID(ctx, business.ID)
	if err != nil {
		return err
	}
	names := make(map[string]struct{}, len(existing))
	for _, category := range existing {
		names[strings.ToLower(category.Name)] = struct{}{}
	}
	for _, name := range DefaultCategoryNames(business.Kind()) {
		if _, ok := names[strings.ToLower(name)]; ok {
			continue
		}
		category := &entity.Category{BusinessID: business.ID, Name: name}
		if err := s.categoryService.Create(ctx, category); err != nil && !richerror.IsAlreadyExists(err) {
			return err
		}
	}
	return nil
}

func DefaultCategoryNames(kind entity.BusinessKind) []string {
	switch kind {
	case entity.BusinessKindRestaurant:
		return []string{"Core offerings", "Drinks", "Other"}
	case entity.BusinessKindCafe:
		return []string{"Coffee", "Food", "Other"}
	case entity.BusinessKindRetail:
		return []string{"Core products", "Seasonal products", "Other"}
	default:
		return []string{"Core offerings", "Other"}
	}
}
