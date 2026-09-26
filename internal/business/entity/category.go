package entity

import "time"

type Category struct {
	ID         uint64
	BusinessID uint64
	Name       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}
