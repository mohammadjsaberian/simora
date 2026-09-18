package product

import (
	"strings"
	"unicode/utf8"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

const opValidate richerror.Op = "ProductRequest.Validate"

type CreateRequest struct {
	TenantID    uint64
	CategoryID  uint64
	Name        string
	Description *string
	UnitPrice   int64
	UnitCost    int64
	Status      entity.ProductStatus
}

func (r *CreateRequest) Validate() error {
	r.normalize()
	if r.Status == "" {
		r.Status = entity.ProductStatusActive
	}
	return validateFields(r.TenantID, 0, false, r.CategoryID, r.Name, r.UnitPrice, r.UnitCost, r.Status)
}

type UpdateRequest struct {
	TenantID    uint64
	ID          uint64
	CategoryID  uint64
	Name        string
	Description *string
	UnitPrice   int64
	UnitCost    int64
	Status      entity.ProductStatus
}

func (r *UpdateRequest) Validate() error {
	r.normalize()
	return validateFields(r.TenantID, r.ID, true, r.CategoryID, r.Name, r.UnitPrice, r.UnitCost, r.Status)
}

type GetRequest struct {
	TenantID uint64
	ID       uint64
}

func (r GetRequest) Validate() error {
	return validateIdentity(r.TenantID, r.ID, true)
}

type ListRequest struct {
	TenantID uint64
}

func (r ListRequest) Validate() error {
	return validateIdentity(r.TenantID, 0, false)
}

type DeleteRequest = GetRequest

func (r *CreateRequest) normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = normalizeOptional(r.Description)
	r.Status = entity.ProductStatus(strings.ToUpper(strings.TrimSpace(string(r.Status))))
}

func (r *UpdateRequest) normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = normalizeOptional(r.Description)
	r.Status = entity.ProductStatus(strings.ToUpper(strings.TrimSpace(string(r.Status))))
}

func normalizeOptional(value *string) *string {
	if value == nil {
		return nil
	}
	normalized := strings.TrimSpace(*value)
	if normalized == "" {
		return nil
	}
	return &normalized
}

func validateFields(
	tenantID, id uint64,
	requireID bool,
	categoryID uint64,
	name string,
	unitPrice, unitCost int64,
	status entity.ProductStatus,
) error {
	if err := validateIdentity(tenantID, id, requireID); err != nil {
		return err
	}
	if name == "" {
		return invalid(constant.ErrProductNameRequired)
	}
	if utf8.RuneCountInString(name) > 255 {
		return invalid(constant.ErrProductNameTooLong)
	}
	if categoryID == 0 {
		return invalid(constant.ErrCategoryIDRequired)
	}
	if unitPrice < 0 {
		return invalid(constant.ErrProductPriceInvalid)
	}
	if unitCost < 0 {
		return invalid(constant.ErrProductCostInvalid)
	}
	if !status.IsValid() {
		return invalid(constant.ErrProductStatusInvalid)
	}
	return nil
}

func validateIdentity(tenantID, id uint64, requireID bool) error {
	if tenantID == 0 {
		return invalid(constant.ErrTenantIDRequired)
	}
	if requireID && id == 0 {
		return invalid(constant.ErrProductIDRequired)
	}
	return nil
}

func invalid(message string) error {
	return richerror.New(opValidate).
		WithKind(richerror.KindInvalid).
		WithMessage(message)
}
