package entity

import "time"

type APIKey struct {
	ID uint64

	TenantID uint64

	Name string

	Key string

	Status Status

	ExpiresAt *time.Time
}

type Status string

const (
	ActiveAPIKey  Status = "active"
	RevokedAPIKey Status = "revoked"
)

func (r Status) IsValid() bool {
	switch r {
	case Status(ActiveAPIKey), Status(RevokedAPIKey):
		return true
	default:
		return false
	}
}
