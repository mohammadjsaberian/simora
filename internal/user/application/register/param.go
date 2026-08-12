package register

import (
	"simora/pkg/validator"
	"strings"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
)

const opValidate richerror.Op = "RegisterRequest.Validate"

type RegisterRequest struct {
	TenantName string
	TenantType entity.TenantType

	Email    string
	Password string
}

func (r *RegisterRequest) Validate() error {

	r.normalize()

	if len(r.TenantName) < 5 {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("tenant name must be at least 5 characters")
	}

	if !r.TenantType.IsValid() {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("invalid tenant type")
	}

	if r.Email == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("email is required")
	}

	if !validator.EmailRegex.MatchString(r.Email) {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("invalid email format")
	}

	if !validator.ValidatePassword(r.Password) {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(
				"password must contain uppercase, lowercase, number and special character",
			)
	}

	return nil
}

func (r *RegisterRequest) normalize() {

	r.TenantName = strings.TrimSpace(r.TenantName)

	r.Email = strings.TrimSpace(
		strings.ToLower(r.Email),
	)
}

type RegisterResponse struct {
	Auth   Auth
	User   User
	Tenant Tenant
}

type Auth struct {
	AccessToken  string
	RefreshToken string
}

type User struct {
	ID    uint64
	Email string
}

type Tenant struct {
	ID   uint64
	Name string
	Type entity.TenantType
}
