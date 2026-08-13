package login

import (
	"strings"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
	"simora/pkg/validator"
)

const opLoginValidate richerror.Op = "LoginRequest.Validate"

type LoginRequest struct {
	Email    string
	Password string
}

func (r *LoginRequest) Validate() error {
	r.normalize()

	if r.Email == "" {
		return richerror.New(opLoginValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrEmailRequired)
	}

	if !validator.EmailRegex.MatchString(r.Email) {
		return richerror.New(opLoginValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidEmailFormat)
	}

	if r.Password == "" {
		return richerror.New(opLoginValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrPasswordRequired)
	}

	return nil
}

func (r *LoginRequest) normalize() {
	r.Email = strings.TrimSpace(
		strings.ToLower(r.Email),
	)
}

type LoginResponse struct {
	Auth Auth
	User User
}

type Auth struct {
	AccessToken  string
	RefreshToken string
}

type User struct {
	ID    uint64
	Email string
}
