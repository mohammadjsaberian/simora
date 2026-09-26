package constant

const (
	ErrBusinessIDRequired = "business_id is required"

	ErrTenantIDRequired = "tenant_id is required"

	ErrBusinessNameRequired = "business name is required"

	ErrInvalidBusinessType    = "invalid business type"
	ErrInvalidBusinessSubtype = "business subtype does not belong to business type"

	ErrCurrencyRequired = "currency is required"

	ErrInvalidCurrency = "invalid currency"

	ErrTimezoneRequired = "timezone is required"

	ErrProductIDRequired    = "product_id is required"
	ErrCategoryIDRequired   = "category_id is required"
	ErrProductNameRequired  = "product name is required"
	ErrProductNameTooLong   = "product name must be at most 255 characters"
	ErrProductPriceInvalid  = "unit_price must be non-negative"
	ErrProductCostInvalid   = "unit_cost must be non-negative"
	ErrProductStatusInvalid = "invalid product status"

	ErrCategoryNameRequired = "category name is required"
	ErrCategoryNameTooLong  = "category name must be at most 100 characters"

	ErrCountryRequired     = "country is required"
	ErrInvalidCountry      = "country must be a two-letter ISO code"
	ErrInvalidBusinessKind = "invalid business kind"
)
