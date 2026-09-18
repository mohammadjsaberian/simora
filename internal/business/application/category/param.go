package category

import (
	"strings"
	"unicode/utf8"

	"simora/internal/business/constant"
	"simora/pkg/richerror"
)

type CreateRequest struct {
	TenantID uint64
	Name     string
}

func (r *CreateRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	if err := validateIdentity(r.TenantID, 0, false); err != nil {
		return err
	}
	return validateName(r.Name)
}

type UpdateRequest struct {
	TenantID uint64
	ID       uint64
	Name     string
}

func (r *UpdateRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	if err := validateIdentity(r.TenantID, r.ID, true); err != nil {
		return err
	}
	return validateName(r.Name)
}

type IDRequest struct {
	TenantID uint64
	ID       uint64
}

func (r IDRequest) Validate() error {
	return validateIdentity(r.TenantID, r.ID, true)
}

type ListRequest struct {
	TenantID uint64
}

func (r ListRequest) Validate() error {
	return validateIdentity(r.TenantID, 0, false)
}

func validateIdentity(tenantID, id uint64, requireID bool) error {
	const op = "application.category.Validate"
	if tenantID == 0 {
		return richerror.New(op).WithKind(richerror.KindInvalid).WithMessage(constant.ErrTenantIDRequired)
	}
	if requireID && id == 0 {
		return richerror.New(op).WithKind(richerror.KindInvalid).WithMessage(constant.ErrCategoryIDRequired)
	}
	return nil
}

func validateName(name string) error {
	const op = "application.category.Validate"
	if name == "" {
		return richerror.New(op).WithKind(richerror.KindInvalid).WithMessage(constant.ErrCategoryNameRequired)
	}
	if utf8.RuneCountInString(name) > 100 {
		return richerror.New(op).WithKind(richerror.KindInvalid).WithMessage(constant.ErrCategoryNameTooLong)
	}
	return nil
}
