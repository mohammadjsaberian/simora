package param

import "time"

type BusinessProfile struct {
	ID             uint64    `json:"id"`
	Name           string    `json:"name"`
	Kind           string    `json:"kind"`
	Country        *string   `json:"country,omitempty"`
	Currency       string    `json:"currency"`
	Timezone       string    `json:"timezone"`
	SetupCompleted bool      `json:"setupCompleted"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type CompleteBusinessSetupRequest struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Country  string `json:"country"`
	Currency string `json:"currency"`
	Timezone string `json:"timezone"`
}

type BusinessBootstrap struct {
	Name         string
	BusinessType string
	Currency     string
	Timezone     string
}
