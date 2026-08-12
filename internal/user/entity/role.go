package entity

type Role struct {
	ID uint64

	Name RoleName

	Description string
}
type RoleName string

const (
	RoleOwner RoleName = "owner"
)

func (r RoleName) IsValid() bool {
	switch r {
	case RoleOwner:
		return true
	default:
		return false
	}
}
