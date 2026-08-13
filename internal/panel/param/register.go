package param

type RegisterRequest struct {
	TenantName string `json:"tenantName"`
	TenantType string `json:"tenantType"`
	Email      string `json:"email"`
	Password   string `json:"password"`
}

type RegisterResponse struct {
	Auth   Auth   `json:"auth"`
	User   User   `json:"user"`
	Tenant Tenant `json:"tenant"`
}

type Auth struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type User struct {
	ID    uint64 `json:"id"`
	Email string `json:"email"`
}

type Tenant struct {
	ID           uint64 `json:"id"`
	Name         string `json:"name"`
	BusinessType string `json:"businessType"`
}
