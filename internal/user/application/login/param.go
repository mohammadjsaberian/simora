package login

import (
	"simora/pkg/validator"
	"strings"

	"simora/pkg/richerror"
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
			WithMessage("email is required")
	}

	if !validator.EmailRegex.MatchString(r.Email) {
		return richerror.New(opLoginValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("invalid email format")
	}

	if r.Password == "" {
		return richerror.New(opLoginValidate).
			WithKind(richerror.KindInvalid).
			WithMessage("password is required")
	}

	return nil
}

func (r *LoginRequest) normalize() {
	r.Email = strings.TrimSpace(
		strings.ToLower(r.Email),
	)
}

type Auth struct {
	AccessToken  string
	RefreshToken string
}

type User struct {
	ID    uint64
	Email string
}
type LoginResponse struct {
	Auth Auth
	User User
}
