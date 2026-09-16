package identity

import (
	"context"

	"simora/contract/events"
	"simora/internal/user/entity"
	"simora/pkg/richerror"
)

func (s *Service) GetOrCreate(
	ctx context.Context,
	req GetOrCreateRequest,
) (GetOrCreateResponse, error) {

	if err := req.ValidateTelegramUser(); err != nil {
		return GetOrCreateResponse{}, err
	}

	_, err := s.userService.GetByTelegramUserID(
		ctx,
		req.TelegramUserID,
	)

	if err == nil {
		return GetOrCreateResponse{}, nil
	}

	if !richerror.IsNotFound(err) {
		return GetOrCreateResponse{}, err
	}

	if err := req.ValidateCreate(); err != nil {
		return GetOrCreateResponse{}, err
	}

	_, tenant, err := s.create(ctx, req)
	if richerror.IsAlreadyExists(err) {
		// A competing request may have created this external identity after our
		// initial lookup. The unique database constraint is the arbiter.
		_, lookupErr := s.userService.GetByTelegramUserID(ctx, req.TelegramUserID)
		if lookupErr == nil {
			return s.Resolve(ctx, req.TelegramUserID)
		}
	}

	if err != nil {
		return GetOrCreateResponse{}, err
	}

	if err := s.eventPublisher.PublishTenantCreated(ctx, events.TenantCreated{
		TenantID:     tenant.ID,
		Name:         tenant.Name,
		BusinessType: string(tenant.BusinessType),
		Currency:     s.bootstrap.Currency,
		Timezone:     s.bootstrap.Timezone,
	}); err != nil {
		return GetOrCreateResponse{}, err
	}

	return GetOrCreateResponse{}, nil
}

func (s *Service) Resolve(
	ctx context.Context,
	telegramUserID int64,
) (GetOrCreateResponse, error) {
	req := GetOrCreateRequest{TelegramUserID: telegramUserID}
	if err := req.ValidateTelegramUser(); err != nil {
		return GetOrCreateResponse{}, err
	}

	_, err := s.userService.GetByTelegramUserID(ctx, telegramUserID)
	if err != nil {
		return GetOrCreateResponse{}, err
	}

	return GetOrCreateResponse{}, nil
}

func (s *Service) create(
	ctx context.Context,
	req GetOrCreateRequest,
) (entity.User, entity.Tenant, error) {
	var created entity.User
	var tenant entity.Tenant
	var err error

	err = s.tx.WithinTransaction(
		ctx,
		func(ctx context.Context) error {

			tenant, err = s.tenantService.Create(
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

			created, err = s.userService.CreateWithoutPassword(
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

	return created, tenant, err
}
