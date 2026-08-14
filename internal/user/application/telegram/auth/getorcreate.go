package auth

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
)

func (s *Service) GetOrCreate(
	ctx context.Context,
	req GetOrCreateRequest,
) error {

	if err := req.ValidateTelegramUser(); err != nil {
		return err
	}

	_, err := s.userService.GetByTelegramUserID(
		ctx,
		req.TelegramUserID,
	)

	if err == nil {
		return nil
	}

	if !richerror.IsNotFound(err) {
		return err
	}

	if err := req.ValidateCreate(); err != nil {
		return err
	}

	err = s.create(ctx, req)
	if richerror.IsAlreadyExists(err) {
		// A competing request may have created this external identity after our
		// initial lookup. The unique database constraint is the arbiter.
		_, lookupErr := s.userService.GetByTelegramUserID(ctx, req.TelegramUserID)
		if lookupErr == nil {
			return nil
		}
	}

	return err
}

func (s *Service) create(
	ctx context.Context,
	req GetOrCreateRequest,
) error {

	return s.tx.WithinTransaction(
		ctx,
		func(ctx context.Context) error {

			tenant, err := s.tenantService.Create(
				ctx,
				req.TenantName,
				req.BusinessType,
			)
			if err != nil {
				return err
			}

			role, err := s.roleService.GetByName(
				ctx,
				entity.RoleOwner,
			)
			if err != nil {
				return err
			}

			_, err = s.userService.CreateWithoutPassword(
				ctx,
				entity.User{
					TenantID:       tenant.ID,
					RoleID:         role.ID,
					TelegramUserID: &req.TelegramUserID,
				},
			)
			if err != nil {
				return err
			}

			return nil
		},
	)
}
