package register

import (
	"context"

	"simora/contract/events"
	"simora/internal/user/entity"

	"simora/pkg/convertor"
)

func (s *Service) Register(
	ctx context.Context,
	req RegisterRequest,
) (RegisterResponse, error) {

	var (
		user   entity.User
		tenant entity.Tenant
		role   entity.Role
	)

	if err := req.Validate(); err != nil {
		return RegisterResponse{}, err
	}

	err := s.tx.WithinTransaction(
		ctx,
		func(ctx context.Context) error {

			var err error

			tenant, err = s.tenantService.Create(
				ctx,
				req.TenantName,
				req.BusinessType,
			)
			if err != nil {
				return err
			}

			role, err = s.roleService.GetByName(
				ctx,
				entity.RoleOwner,
			)
			if err != nil {
				return err
			}

			user, err = s.userService.Create(
				ctx,
				entity.User{
					TenantID: tenant.ID,
					RoleID:   role.ID,
					Email:    &req.Email,
				},
				req.Password,
			)
			if err != nil {
				return err
			}

			return nil
		},
	)

	if err != nil {
		return RegisterResponse{}, err
	}

	err = s.eventPublisher.PublishTenantCreated(
		ctx,
		events.TenantCreated{
			TenantID:     tenant.ID,
			Name:         tenant.Name,
			BusinessType: string(tenant.BusinessType),
			Currency:     s.bootstrap.Currency,
			Timezone:     s.bootstrap.Timezone,
		},
	)
	if err != nil {
		return RegisterResponse{}, err
	}

	tokens, err := s.authService.GeneratePair(
		user.ID,
		user.TenantID,
		user.RoleID,
	)
	if err != nil {
		return RegisterResponse{}, err
	}

	return RegisterResponse{
		Auth: Auth{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		},

		User: User{
			ID:    user.ID,
			Email: convertor.StringValue(user.Email),
		},

		Tenant: Tenant{
			ID:           tenant.ID,
			Name:         tenant.Name,
			BusinessType: tenant.BusinessType,
		},
	}, nil
}
