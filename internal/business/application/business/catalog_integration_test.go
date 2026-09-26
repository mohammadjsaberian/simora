package business_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	categoryapp "simora/internal/business/application/category"
	productapp "simora/internal/business/application/product"
	setupapp "simora/internal/business/application/setup"
	"simora/internal/business/entity"
	businessrepo "simora/internal/business/repository/psql/business"
	categoryrepo "simora/internal/business/repository/psql/category"
	productrepo "simora/internal/business/repository/psql/product"
	businessservice "simora/internal/business/service/business"
	categoryservice "simora/internal/business/service/category"
	productservice "simora/internal/business/service/product"
	"simora/pkg/richerror"
)

func TestBusinessSetupCategoryAndProductFlow(t *testing.T) {
	cleanup()

	businessDomain := businessservice.New(businessrepo.New(testDB))
	categoryDomain := categoryservice.New(categoryrepo.New(testDB))
	productDomain := productservice.New(productrepo.New(testDB))
	setupUC := setupapp.New(businessDomain, categoryDomain)
	categoryUC := categoryapp.New(categoryDomain, businessDomain)
	productUC := productapp.New(productDomain, businessDomain, categoryDomain)

	profile, err := setupUC.Complete(ctx, setupapp.CompleteRequest{
		TenantID: 500, Name: "Bahar", Kind: entity.BusinessKindRestaurant,
		Country: "IR", Currency: "IRR", Timezone: "Asia/Tehran",
	})
	require.NoError(t, err)
	require.True(t, profile.SetupCompleted)

	categories, err := categoryUC.ListCategories(ctx, categoryapp.ListRequest{TenantID: 500})
	require.NoError(t, err)
	require.Len(t, categories, 3)

	created, err := productUC.CreateProduct(ctx, productapp.CreateRequest{
		TenantID: 500, CategoryID: categories[0].ID, Name: "House Special",
		UnitPrice: 250000, UnitCost: 90000, Status: entity.ProductStatusActive,
	})
	require.NoError(t, err)
	require.Equal(t, categories[0].ID, created.CategoryID)

	listed, err := productUC.ListProducts(ctx, productapp.ListRequest{TenantID: 500})
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Equal(t, created.ID, listed[0].ID)

	_, err = productUC.CreateProduct(ctx, productapp.CreateRequest{
		TenantID: 500, CategoryID: categories[0].ID, Name: "Invalid",
		UnitPrice: -1, UnitCost: 0, Status: entity.ProductStatusActive,
	})
	require.True(t, richerror.IsInvalid(err))

	_, err = setupUC.Complete(ctx, setupapp.CompleteRequest{
		TenantID: 501, Name: "Other business", Kind: entity.BusinessKindRetail,
		Country: "IR", Currency: "IRR", Timezone: "Asia/Tehran",
	})
	require.NoError(t, err)
	_, err = productUC.CreateProduct(ctx, productapp.CreateRequest{
		TenantID: 501, CategoryID: categories[0].ID, Name: "Foreign category",
		UnitPrice: 10, UnitCost: 5, Status: entity.ProductStatusActive,
	})
	require.True(t, richerror.IsNotFound(err))

	err = categoryUC.DeleteCategory(ctx, categoryapp.IDRequest{TenantID: 500, ID: categories[0].ID})
	require.True(t, richerror.IsConflict(err))
}
