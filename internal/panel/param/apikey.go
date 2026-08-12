package param

import (
	"time"

	"simora/pkg/timestamp"
)

type CreateAPIKeyRequest struct {
	Name      string     `json:"name"`
	ExpiresAt *time.Time `json:"expiresAt"`
}

type UpdateAPIKeyRequest struct {
	ID        uint64     `json:"-"`
	Name      string     `json:"name"`
	Key       string     `json:"key"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expiresAt"`
}

type APIKeyResponse struct {
	ID        uint64               `json:"id"`
	Name      string               `json:"name"`
	Key       string               `json:"key"`
	Status    string               `json:"status"`
	ExpiresAt *timestamp.Timestamp `json:"expiresAt"`
}

type APIKeyItem struct {
	ID        uint64               `json:"id"`
	Name      string               `json:"name"`
	Status    string               `json:"status"`
	ExpiresAt *timestamp.Timestamp `json:"expiresAt"`
}
