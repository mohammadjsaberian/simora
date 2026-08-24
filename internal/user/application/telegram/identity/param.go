package identity

import (
	"strings"

	"simora/internal/user/entity"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

const opValidate = "telegram.auth.validate"

type GetOrCreateRequest struct {
	TelegramUserID int64

	TenantName string

	BusinessType entity.TenantBusinessType
}

func (r *GetOrCreateRequest) ValidateTelegramUser() error {
	if r.TelegramUserID <= 0 {
		return richerror.New(opValidate).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrTelegramUserIDRequired)
	}

	return nil
}

func (r *GetOrCreateRequest) ValidateCreate() error {
	r.normalize()

	if err := r.ValidateTelegramUser(); err != nil {
		return err
	}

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

	return nil
}

func (r *GetOrCreateRequest) normalize() {
	r.TenantName = strings.TrimSpace(r.TenantName)
}

type GetOrCreateResponse struct {
	AccessToken string
}
