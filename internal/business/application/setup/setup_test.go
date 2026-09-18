package setup_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	setupapp "simora/internal/business/application/setup"
	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

type businessFake struct {
	nextID   uint64
	byTenant map[uint64]*entity.Business
}

func (f *businessFake) Create(_ context.Context, business *entity.Business) error {
	if _, exists := f.byTenant[business.TenantID]; exists {
		return richerror.New("fake.business").WithKind(richerror.KindAlreadyExists).WithMessage(constant.ErrBusinessAlreadyExists)
	}
	business.ID = f.nextID
	f.nextID++
	f.byTenant[business.TenantID] = business
	return nil
}

func (f *businessFake) GetByTenantID(_ context.Context, tenantID uint64) (*entity.Business, error) {
	business, ok := f.byTenant[tenantID]
	if !ok {
		return nil, richerror.New("fake.business").WithKind(richerror.KindNotFound).WithMessage(constant.ErrBusinessNotFound)
	}
	return business, nil
}

func (f *businessFake) Update(_ context.Context, business *entity.Business) error {
	f.byTenant[business.TenantID] = business
	return nil
}

type categoryFake struct {
	nextID     uint64
	categories []entity.Category
}

func (f *categoryFake) Create(_ context.Context, category *entity.Category) error {
	category.ID = f.nextID
	f.nextID++
	f.categories = append(f.categories, *category)
	return nil
}

func (f *categoryFake) GetByBusinessID(_ context.Context, businessID uint64) ([]entity.Category, error) {
	result := make([]entity.Category, 0)
	for _, category := range f.categories {
		if category.BusinessID == businessID {
			result = append(result, category)
		}
	}
	return result, nil
}

func TestCompleteBusinessSetupCreatesProfileAndTemplates(t *testing.T) {
	businesses := &businessFake{nextID: 41, byTenant: make(map[uint64]*entity.Business)}
	categories := &categoryFake{nextID: 1}
	uc := setupapp.New(businesses, categories)

	profile, err := uc.Complete(context.Background(), setupapp.CompleteRequest{
		TenantID: 7, Name: "Bahar", Kind: entity.BusinessKindRestaurant,
		Country: "ir", Currency: "irr", Timezone: "Asia/Tehran",
	})
	require.NoError(t, err)
	require.True(t, profile.SetupCompleted)
	require.Equal(t, entity.BusinessTypeFoodAndBeverage, profile.BusinessType)
	require.Equal(t, entity.BusinessKindRestaurant, profile.Kind())
	require.Equal(t, "IR", *profile.Country)
	require.Equal(t, "IRR", profile.Currency)
	require.Len(t, categories.categories, 5)

	_, err = uc.Complete(context.Background(), setupapp.CompleteRequest{
		TenantID: 7, Name: "Bahar", Kind: entity.BusinessKindRestaurant,
		Country: "IR", Currency: "IRR", Timezone: "Asia/Tehran",
	})
	require.NoError(t, err)
	require.Len(t, categories.categories, 5)
}

func TestCompleteBusinessSetupRejectsInvalidSettings(t *testing.T) {
	uc := setupapp.New(
		&businessFake{nextID: 1, byTenant: make(map[uint64]*entity.Business)},
		&categoryFake{nextID: 1},
	)
	_, err := uc.Complete(context.Background(), setupapp.CompleteRequest{
		TenantID: 1, Name: "Business", Kind: entity.BusinessKindRetail,
		Country: "invalid", Currency: "USD", Timezone: "Unknown/Timezone",
	})
	require.True(t, richerror.IsInvalid(err))
}
