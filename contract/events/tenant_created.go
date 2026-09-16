package events

type TenantCreated struct {
	TenantID     uint64 `json:"tenant_id"`
	Name         string `json:"name"`
	BusinessType string `json:"business_type"`
	Currency     string `json:"currency"`
	Timezone     string `json:"timezone"`
}
