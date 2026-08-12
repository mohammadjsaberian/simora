package entity

type User struct {
	ID uint64

	TenantID uint64
	RoleID   uint64

	FirstName *string
	LastName  *string

	Email string

	PhoneNumber *string

	PasswordHash string

	IsStaff bool

	Status string
}
