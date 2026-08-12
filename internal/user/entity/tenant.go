package entity

import "time"

type Tenant struct {
	ID        uint64
	Name      string
	Type      TenantType
	Status    string
	CreatedAt time.Time
}
type TenantType string

const (
	GameTenant TenantType = "game"
	AppTenant  TenantType = "app"
)

func (t TenantType) IsValid() bool {
	switch t {
	case GameTenant, AppTenant:
		return true
	default:
		return false
	}
}
