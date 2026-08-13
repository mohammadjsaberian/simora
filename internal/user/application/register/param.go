package register

import (
	"strings"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
	"simora/pkg/validator"
)

const opValidate richerror.Op = "RegisterRequest.Validate"

type RegisterRequest struct {
	TenantName   string
	BusinessType entity.TenantBusinessType

	Email    string
	Password string
}

func (r *RegisterRequest) Validate() error {
	r.normalize()

	if r.TenantName == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrTenantNameRequired)
	}

	if len(r.TenantName) < 5 {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrTenantNameTooShort)
	}

	if !r.BusinessType.IsValid() {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidTenantBusinessType)
	}

	if r.Email == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrEmailRequired)
	}

	if !validator.EmailRegex.MatchString(r.Email) {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidEmailFormat)
	}

	if r.Password == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrPasswordRequired)
	}

	if !validator.ValidatePassword(r.Password) {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrPasswordRequirements)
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
	ID           uint64
	Name         string
	BusinessType entity.TenantBusinessType
}
