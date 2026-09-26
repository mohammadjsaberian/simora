package setup

import (
	"strings"
	"time"
	"unicode"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

type GetProfileRequest struct {
	TenantID uint64
}

func (r GetProfileRequest) Validate() error {
	if r.TenantID == 0 {
		return invalid(constant.ErrTenantIDRequired)
	}
	return nil
}

type CompleteRequest struct {
	TenantID uint64
	Name     string
	Kind     entity.BusinessKind
	Country  string
	Currency string
	Timezone string
}

func (r *CompleteRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Country = strings.ToUpper(strings.TrimSpace(r.Country))
	r.Currency = strings.ToUpper(strings.TrimSpace(r.Currency))
	r.Timezone = strings.TrimSpace(r.Timezone)

	if r.TenantID == 0 {
		return invalid(constant.ErrTenantIDRequired)
	}
	if r.Name == "" {
		return invalid(constant.ErrBusinessNameRequired)
	}
	if !r.Kind.IsValid() {
		return invalid(constant.ErrInvalidBusinessKind)
	}
	if len(r.Country) != 2 || !allLetters(r.Country) {
		return invalid(constant.ErrInvalidCountry)
	}
	if len(r.Currency) != 3 || !allLetters(r.Currency) {
		return invalid(constant.ErrInvalidCurrency)
	}
	if r.Timezone == "" {
		return invalid(constant.ErrTimezoneRequired)
	}
	if _, err := time.LoadLocation(r.Timezone); err != nil {
		return invalid(constant.ErrTimezoneRequired)
	}
	return nil
}

func allLetters(value string) bool {
	for _, r := range value {
		if !unicode.IsLetter(r) || r > unicode.MaxASCII {
			return false
		}
	}
	return true
}

func invalid(message string) error {
	return richerror.New("application.setup.Validate").
		WithKind(richerror.KindInvalid).
		WithMessage(message)
}
