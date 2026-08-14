package entity

import "time"

type User struct {
	ID uint64

	TenantID uint64
	RoleID   uint64

	TelegramUserID *int64

	FirstName *string
	LastName  *string

	Email *string

	PhoneNumber *string

	PasswordHash *string

	IsStaff    bool
	IsVerified bool

	Status string

	CreatedAt time.Time
}
