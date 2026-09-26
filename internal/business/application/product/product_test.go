package product_test

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	productapp "simora/internal/business/application/product"
	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

type businessServiceFake struct {
	byTenant map[uint64]*entity.Business
}

func (f *businessServiceFake) GetByTenantID(_ context.Context, tenantID uint64) (*entity.Business, error) {
	business, ok := f.byTenant[tenantID]
	if !ok {
		return nil, richerror.New("fake.business.GetByTenantID").
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrBusinessNotFound)
	}
	copy := *business
	return &copy, nil
}

type productServiceFake struct {
	nextID   uint64
	products map[uint64]entity.Product
}

type categoryServiceFake struct {
	categories map[uint64]entity.Category
}

func (f *categoryServiceFake) GetByID(_ context.Context, businessID, id uint64) (*entity.Category, error) {
	category, ok := f.categories[id]
	if !ok || category.BusinessID != businessID {
		return nil, richerror.New("fake.category").
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrCategoryNotFound)
	}
	copy := category
	return &copy, nil
}

func newProductServiceFake() *productServiceFake {
	return &productServiceFake{nextID: 1, products: make(map[uint64]entity.Product)}
}

func (f *productServiceFake) Create(_ context.Context, product *entity.Product) error {
	now := time.Now().UTC()
	product.ID = f.nextID
	f.nextID++
	product.CreatedAt = now
	product.UpdatedAt = now
	f.products[product.ID] = *product
	return nil
}

func (f *productServiceFake) GetByID(_ context.Context, businessID, id uint64) (*entity.Product, error) {
	product, ok := f.products[id]
	if !ok || product.BusinessID != businessID {
		return nil, productNotFound()
	}
	copy := product
	return &copy, nil
}

func (f *productServiceFake) GetByBusinessID(_ context.Context, businessID uint64) ([]entity.Product, error) {
	products := make([]entity.Product, 0)
	for _, product := range f.products {
		if product.BusinessID == businessID {
			products = append(products, product)
		}
	}
	sort.Slice(products, func(i, j int) bool { return products[i].ID < products[j].ID })
	return products, nil
}

func (f *productServiceFake) Update(_ context.Context, product *entity.Product) error {
	stored, ok := f.products[product.ID]
	if !ok || stored.BusinessID != product.BusinessID {
		return productNotFound()
	}
	product.UpdatedAt = stored.UpdatedAt.Add(time.Second)
	f.products[product.ID] = *product
	return nil
}

func (f *productServiceFake) Delete(_ context.Context, businessID, id uint64) error {
	product, ok := f.products[id]
	if !ok || product.BusinessID != businessID {
		return productNotFound()
	}
	delete(f.products, id)
	return nil
}

func productNotFound() error {
	return richerror.New("fake.product").
		WithKind(richerror.KindNotFound).
		WithMessage(constant.ErrProductNotFound)
}

func newUseCase() (*productapp.Service, *productServiceFake) {
	products := newProductServiceFake()
	businesses := &businessServiceFake{byTenant: map[uint64]*entity.Business{
		1: {ID: 101, TenantID: 1, Name: "First"},
		2: {ID: 202, TenantID: 2, Name: "Second"},
	}}
	categories := &categoryServiceFake{categories: map[uint64]entity.Category{
		1001: {ID: 1001, BusinessID: 101, Name: "First category"},
		2002: {ID: 2002, BusinessID: 202, Name: "Second category"},
	}}
	return productapp.New(products, businesses, categories), products
}

func TestProductValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  productapp.CreateRequest
	}{
		{"tenant required", productapp.CreateRequest{Name: "Product", Status: entity.ProductStatusActive}},
		{"category required", productapp.CreateRequest{TenantID: 1, Name: "Product", Status: entity.ProductStatusActive}},
		{"name required", productapp.CreateRequest{TenantID: 1, CategoryID: 1001, Status: entity.ProductStatusActive}},
		{"negative price", productapp.CreateRequest{TenantID: 1, CategoryID: 1001, Name: "Product", UnitPrice: -1, Status: entity.ProductStatusActive}},
		{"negative cost", productapp.CreateRequest{TenantID: 1, CategoryID: 1001, Name: "Product", UnitCost: -1, Status: entity.ProductStatusActive}},
		{"invalid status", productapp.CreateRequest{TenantID: 1, CategoryID: 1001, Name: "Product", Status: "ARCHIVED"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.req.Validate()
			require.Error(t, err)
			require.True(t, richerror.IsInvalid(err))
		})
	}

	req := productapp.CreateRequest{TenantID: 1, CategoryID: 1001, Name: "  Product  "}
	require.NoError(t, req.Validate())
	require.Equal(t, "Product", req.Name)
	require.Equal(t, entity.ProductStatusActive, req.Status)
}

func TestCreateAndListProducts(t *testing.T) {
	uc, _ := newUseCase()
	description := "  useful product  "

	created, err := uc.CreateProduct(context.Background(), productapp.CreateRequest{
		TenantID: 1, CategoryID: 1001, Name: "  Product A  ", Description: &description,
		UnitPrice: 125000, UnitCost: 80000,
	})
	require.NoError(t, err)
	require.Equal(t, uint64(101), created.BusinessID)
	require.Equal(t, uint64(1001), created.CategoryID)
	require.Equal(t, "Product A", created.Name)
	require.Equal(t, "useful product", *created.Description)
	require.Equal(t, entity.ProductStatusActive, created.Status)

	products, err := uc.ListProducts(context.Background(), productapp.ListRequest{TenantID: 1})
	require.NoError(t, err)
	require.Len(t, products, 1)
	require.Equal(t, created.ID, products[0].ID)
}

func TestUpdateProduct(t *testing.T) {
	uc, _ := newUseCase()
	created, err := uc.CreateProduct(context.Background(), productapp.CreateRequest{
		TenantID: 1, CategoryID: 1001, Name: "Before", Status: entity.ProductStatusActive,
	})
	require.NoError(t, err)

	updated, err := uc.UpdateProduct(context.Background(), productapp.UpdateRequest{
		TenantID: 1, ID: created.ID, CategoryID: 1001, Name: "After", UnitPrice: 20,
		UnitCost: 10, Status: entity.ProductStatusInactive,
	})
	require.NoError(t, err)
	require.Equal(t, "After", updated.Name)
	require.Equal(t, int64(20), updated.UnitPrice)
	require.Equal(t, entity.ProductStatusInactive, updated.Status)
}

func TestDeleteProduct(t *testing.T) {
	uc, _ := newUseCase()
	created, err := uc.CreateProduct(context.Background(), productapp.CreateRequest{
		TenantID: 1, CategoryID: 1001, Name: "Delete me", Status: entity.ProductStatusActive,
	})
	require.NoError(t, err)

	require.NoError(t, uc.DeleteProduct(context.Background(), productapp.DeleteRequest{
		TenantID: 1, ID: created.ID,
	}))
	_, err = uc.GetProduct(context.Background(), productapp.GetRequest{TenantID: 1, ID: created.ID})
	require.True(t, richerror.IsNotFound(err))
}

func TestBusinessIsolation(t *testing.T) {
	uc, _ := newUseCase()
	created, err := uc.CreateProduct(context.Background(), productapp.CreateRequest{
		TenantID: 1, CategoryID: 1001, Name: "Private", Status: entity.ProductStatusActive,
	})
	require.NoError(t, err)

	_, err = uc.GetProduct(context.Background(), productapp.GetRequest{TenantID: 2, ID: created.ID})
	require.True(t, richerror.IsNotFound(err))

	_, err = uc.UpdateProduct(context.Background(), productapp.UpdateRequest{
		TenantID: 2, ID: created.ID, CategoryID: 2002, Name: "Stolen", Status: entity.ProductStatusActive,
	})
	require.True(t, richerror.IsNotFound(err))

	err = uc.DeleteProduct(context.Background(), productapp.DeleteRequest{TenantID: 2, ID: created.ID})
	require.True(t, richerror.IsNotFound(err))

	products, err := uc.ListProducts(context.Background(), productapp.ListRequest{TenantID: 2})
	require.NoError(t, err)
	require.Empty(t, products)

	ownerProduct, err := uc.GetProduct(context.Background(), productapp.GetRequest{TenantID: 1, ID: created.ID})
	require.NoError(t, err)
	require.Equal(t, "Private", ownerProduct.Name)
}
