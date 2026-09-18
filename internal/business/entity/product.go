package entity

import "time"

type ProductStatus string

const (
	ProductStatusActive   ProductStatus = "ACTIVE"
	ProductStatusInactive ProductStatus = "INACTIVE"
)

func (s ProductStatus) IsValid() bool {
	switch s {
	case ProductStatusActive, ProductStatusInactive:
		return true
	default:
		return false
	}
}

// Product is a generic offering owned by a business. Monetary values are
// stored in the business currency's minor unit to avoid floating-point loss.
type Product struct {
	ID          uint64
	BusinessID  uint64
	CategoryID  uint64
	Name        string
	Description *string
	UnitPrice   int64
	UnitCost    int64
	Status      ProductStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
