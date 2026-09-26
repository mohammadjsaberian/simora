package getme

import (
	"context"
	"simora/pkg/convertor"
)

func (s *Service) GetMe(
	ctx context.Context,
	userID uint64,
) (Response, error) {

	user, err := s.userService.GetByID(ctx, userID)
	if err != nil {
		return Response{}, err
	}

	tenant, err := s.tenantService.GetByID(ctx, user.TenantID)
	if err != nil {
		return Response{}, err
	}

	role, err := s.roleService.GetByID(ctx, user.RoleID)
	if err != nil {
		return Response{}, err
	}

	return Response{
		ID:          user.ID,
		Email:       convertor.StringValue(user.Email),
		FirstName:   convertor.StringValue(user.FirstName),
		LastName:    convertor.StringValue(user.LastName),
		PhoneNumber: convertor.StringValue(user.PhoneNumber),

		Tenant: Tenant{
			ID:           tenant.ID,
			Name:         tenant.Name,
			BusinessType: tenant.BusinessType,
			Currency:     s.bootstrap.Currency,
			Timezone:     s.bootstrap.Timezone,
		},

		Role: Role{
			ID:   role.ID,
			Name: string(role.Name),
		},
	}, nil
}
