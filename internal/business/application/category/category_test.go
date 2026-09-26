package category_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	categoryapp "simora/internal/business/application/category"
	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

type businessFake struct {
	byTenant map[uint64]*entity.Business
}

func (f *businessFake) GetByTenantID(_ context.Context, tenantID uint64) (*entity.Business, error) {
	business, ok := f.byTenant[tenantID]
	if !ok {
		return nil, richerror.New("fake.business").WithKind(richerror.KindNotFound).WithMessage(constant.ErrBusinessNotFound)
	}
	copy := *business
	return &copy, nil
}

type categoryFake struct {
	nextID     uint64
	categories map[uint64]entity.Category
}

func (f *categoryFake) Create(_ context.Context, category *entity.Category) error {
	category.ID = f.nextID
	f.nextID++
	category.CreatedAt = time.Now()
	category.UpdatedAt = category.CreatedAt
	f.categories[category.ID] = *category
	return nil
}

func (f *categoryFake) GetByID(_ context.Context, businessID, id uint64) (*entity.Category, error) {
	category, ok := f.categories[id]
	if !ok || category.BusinessID != businessID {
		return nil, categoryNotFound()
	}
	copy := category
	return &copy, nil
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

func (f *categoryFake) Update(_ context.Context, category *entity.Category) error {
	stored, ok := f.categories[category.ID]
	if !ok || stored.BusinessID != category.BusinessID {
		return categoryNotFound()
	}
	f.categories[category.ID] = *category
	return nil
}

func (f *categoryFake) Delete(_ context.Context, businessID, id uint64) error {
	category, ok := f.categories[id]
	if !ok || category.BusinessID != businessID {
		return categoryNotFound()
	}
	delete(f.categories, id)
	return nil
}

func categoryNotFound() error {
	return richerror.New("fake.category").WithKind(richerror.KindNotFound).WithMessage(constant.ErrCategoryNotFound)
}

func TestCategoryCreationAndOwnership(t *testing.T) {
	repository := &categoryFake{nextID: 1, categories: make(map[uint64]entity.Category)}
	uc := categoryapp.New(repository, &businessFake{byTenant: map[uint64]*entity.Business{
		1: {ID: 10, TenantID: 1},
		2: {ID: 20, TenantID: 2},
	}})

	created, err := uc.CreateCategory(context.Background(), categoryapp.CreateRequest{TenantID: 1, Name: "  Drinks  "})
	require.NoError(t, err)
	require.Equal(t, uint64(10), created.BusinessID)
	require.Equal(t, "Drinks", created.Name)

	_, err = uc.GetCategory(context.Background(), categoryapp.IDRequest{TenantID: 2, ID: created.ID})
	require.True(t, richerror.IsNotFound(err))

	err = uc.DeleteCategory(context.Background(), categoryapp.IDRequest{TenantID: 2, ID: created.ID})
	require.True(t, richerror.IsNotFound(err))

	ownerCategory, err := uc.GetCategory(context.Background(), categoryapp.IDRequest{TenantID: 1, ID: created.ID})
	require.NoError(t, err)
	require.Equal(t, "Drinks", ownerCategory.Name)
}
