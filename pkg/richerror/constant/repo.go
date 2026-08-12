package constant

const (

	// =========================
	// Tenant
	// =========================

	ErrCreateTenant = "failed to create tenant"
	ErrGetTenant    = "failed to get tenant"
	ErrListTenant   = "failed to list tenants"
	ErrUpdateTenant = "failed to update tenant"
	ErrDeleteTenant = "failed to delete tenant"

	ErrTenantNotFound     = "tenant not found"
	ErrTenantTypeNotFound = "tenant type not found"

	ErrCheckTenantExists = "tenant already exists"
	// =========================
	// User
	// =========================
	ErrCreateUser = "failed to create user"
	ErrGetUser    = "failed to get user"
	ErrListUser   = "failed to list users"
	ErrUpdateUser = "failed to update user"

	ErrUpdatePassword = "failed to update user password"
	ErrUpdateStatus   = "failed to update user status"
	ErrUpdateStaff    = "failed to update user staff status"

	ErrUserNotFound = "user not found"

	ErrEmailAlreadyExists = "email already exists"
	ErrPhoneAlreadyExists = "phone number already exists"
	// =========================
	// Role
	// =========================

	ErrCreateRole = "failed to create role"
	ErrGetRole    = "failed to get role"
	ErrListRole   = "failed to list roles"
	ErrUpdateRole = "failed to update role"
	ErrDeleteRole = "failed to delete role"

	ErrRoleNotFound = "role not found"

	// =========================
	// Permission
	// =========================

	ErrCreatePermission = "failed to create permission"
	ErrGetPermission    = "failed to get permission"
	ErrListPermission   = "failed to list permissions"
	ErrUpdatePermission = "failed to update permission"
	ErrDeletePermission = "failed to delete permission"

	ErrPermissionNotFound = "permission not found"

	// =========================
	// Role Permission
	// =========================

	ErrAssignPermission   = "failed to assign permission to role"
	ErrRemovePermission   = "failed to remove permission from role"
	ErrListRolePermission = "failed to list role permissions"

	ErrRolePermissionNotFound = "role permission not found"

	// =========================
	// API Key
	// =========================

	ErrCreateAPIKey = "failed to create api key"
	ErrGetAPIKey    = "failed to get api key"
	ErrListAPIKey   = "failed to list api keys"
	ErrUpdateAPIKey = "failed to update api key"
	ErrDeleteAPIKey = "failed to delete api key"

	ErrAPIKeyNotFound = "api key not found"

	ErrAPIKeyAlreadyExists = "api key already exists"
	ErrAPIKeyExpired       = "api key has expired"
	ErrAPIKeyInactive      = "api key is inactive"

	// =========================
	// Authentication
	// =========================

	InvalidCredentials = "invalid credentials"

	Unauthorized = "unauthorized"

	Forbidden = "forbidden"

	// =========================
	// General
	// =========================

	UnexpectedError = "unexpected error"

	ValidationFailed = "validation failed"

	ResourceNotFound = "resource not found"
)
