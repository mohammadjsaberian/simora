package getme

import "simora/internal/user/entity"

type Response struct {
	ID          uint64
	Email       string
	FirstName   string
	LastName    string
	PhoneNumber string

	Tenant Tenant
	Role   Role
}

type Tenant struct {
	ID           uint64
	Name         string
	BusinessType entity.TenantBusinessType
	Currency     string
	Timezone     string
}

type Role struct {
	ID   uint64
	Name string
}
