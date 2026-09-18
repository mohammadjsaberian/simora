package param

import "time"

type Product struct {
	ID          uint64    `json:"id"`
	BusinessID  uint64    `json:"businessId"`
	CategoryID  uint64    `json:"categoryId"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	UnitPrice   int64     `json:"unitPrice"`
	UnitCost    int64     `json:"unitCost"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type CreateProductRequest struct {
	CategoryID  uint64  `json:"categoryId"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	UnitPrice   int64   `json:"unitPrice"`
	UnitCost    int64   `json:"unitCost"`
	Status      string  `json:"status"`
}

type UpdateProductRequest = CreateProductRequest
