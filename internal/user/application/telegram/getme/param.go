package getme

import "simora/internal/user/entity"

type GetMeRequest struct {
	TelegramUserID int64
}
type GetMeResponse struct {
	ID          uint64
	Email       string
	FirstName   string
	LastName    string
	PhoneNumber string

	Tenant Tenant
}

type Tenant struct {
	ID           uint64
	Name         string
	BusinessType entity.TenantBusinessType
}
