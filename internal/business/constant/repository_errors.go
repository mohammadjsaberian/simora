package constant

const (
	//Business Repo
	ErrBusinessAlreadyExists = "business already exists"
	ErrCreateBusiness        = "create business failed"
	ErrBusinessNotFound      = "business not found"
	ErrGetBusiness           = "get business failed"
	ErrUpdateBusiness        = "update business failed"
	ErrDeleteBusiness        = "delete business failed"

	// Product repository.
	ErrCreateProduct   = "create product failed"
	ErrProductNotFound = "product not found"
	ErrGetProduct      = "get product failed"
	ErrListProducts    = "list products failed"
	ErrUpdateProduct   = "update product failed"
	ErrDeleteProduct   = "delete product failed"

	ErrCategoryAlreadyExists = "category already exists"
	ErrCreateCategory        = "create category failed"
	ErrCategoryNotFound      = "category not found"
	ErrGetCategory           = "get category failed"
	ErrListCategories        = "list categories failed"
	ErrUpdateCategory        = "update category failed"
	ErrDeleteCategory        = "delete category failed"
	ErrCategoryInUse         = "category is used by one or more products"
)
