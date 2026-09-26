package constant

const (
	// =========================
	// Validation
	// =========================

	ErrTenantNameRequired        = "tenant name is required"
	ErrTenantNameTooShort        = "tenant name must be at least 3 characters"
	ErrInvalidTenantBusinessType = "invalid tenant business type"

	ErrEmailRequired      = "email is required"
	ErrInvalidEmailFormat = "invalid email format"

	ErrPasswordRequired     = "password is required"
	ErrPasswordRequirements = "password must contain uppercase, lowercase, number and special character"
)
