package param

import "time"

type Category struct {
	ID         uint64    `json:"id"`
	BusinessID uint64    `json:"businessId"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type CategoryRequest struct {
	Name string `json:"name"`
}
