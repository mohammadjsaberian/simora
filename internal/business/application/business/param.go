package business

import (
	"strings"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

const opValidate richerror.Op = "BusinessRequest.Validate"

type CreateRequest struct {
	TenantID        uint64
	Name            string
	BusinessType    entity.BusinessType
	BusinessSubtype *string
	Description     *string
	Currency        string
	Timezone        string
}

func (r *CreateRequest) Validate() error {
	r.normalize()

	if r.TenantID == 0 {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrTenantIDRequired)
	}

	if r.Name == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrBusinessNameRequired)
	}

	if !r.BusinessType.IsValid() {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidBusinessType)
	}
	if r.BusinessSubtype != nil && !entity.IsValidBusinessSubtype(r.BusinessType, *r.BusinessSubtype) {
		return richerror.New(opValidate).WithKind(richerror.KindInvalid).WithMessage(constant.ErrInvalidBusinessSubtype)
	}

	if r.Currency == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrCurrencyRequired)
	}

	if len(r.Currency) != 3 {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidCurrency)
	}

	if r.Timezone == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrTimezoneRequired)
	}

	return nil
}

func (r *CreateRequest) normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Currency = strings.ToUpper(
		strings.TrimSpace(r.Currency),
	)
	r.Timezone = strings.TrimSpace(r.Timezone)

	if r.BusinessSubtype != nil {
		value := entity.NormalizeBusinessSubtype(*r.BusinessSubtype)

		if value == "" {
			r.BusinessSubtype = nil
		} else {
			r.BusinessSubtype = &value
		}
	}

	if r.Description != nil {
		value := strings.TrimSpace(*r.Description)

		if value == "" {
			r.Description = nil
		} else {
			r.Description = &value
		}
	}
}

type UpdateRequest struct {
	ID              uint64
	Name            string
	BusinessType    entity.BusinessType
	BusinessSubtype *string
	Description     *string
	Currency        string
	Timezone        string
}

func (r *UpdateRequest) Validate() error {
	r.normalize()

	if r.ID == 0 {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrBusinessIDRequired)
	}

	if r.Name == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrBusinessNameRequired)
	}

	if !r.BusinessType.IsValid() {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidBusinessType)
	}
	if r.BusinessSubtype != nil && !entity.IsValidBusinessSubtype(r.BusinessType, *r.BusinessSubtype) {
		return richerror.New(opValidate).WithKind(richerror.KindInvalid).WithMessage(constant.ErrInvalidBusinessSubtype)
	}

	if r.Currency == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrCurrencyRequired)
	}

	if len(r.Currency) != 3 {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidCurrency)
	}

	if r.Timezone == "" {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrTimezoneRequired)
	}

	return nil
}

func (r *UpdateRequest) normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Currency = strings.ToUpper(
		strings.TrimSpace(r.Currency),
	)
	r.Timezone = strings.TrimSpace(r.Timezone)

	if r.BusinessSubtype != nil {
		value := entity.NormalizeBusinessSubtype(*r.BusinessSubtype)

		if value == "" {
			r.BusinessSubtype = nil
		} else {
			r.BusinessSubtype = &value
		}
	}

	if r.Description != nil {
		value := strings.TrimSpace(*r.Description)

		if value == "" {
			r.Description = nil
		} else {
			r.Description = &value
		}
	}
}
