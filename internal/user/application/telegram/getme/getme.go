package getme

import (
	"context"

	"simora/pkg/convertor"
)

func (s *Service) GetMe(
	ctx context.Context,
	param GetMeRequest,
) (GetMeResponse, error) {

	user, err := s.userService.GetByTelegramUserID(
		ctx,
		param.TelegramUserID,
	)
	if err != nil {
		return GetMeResponse{}, err
	}

	tenant, err := s.tenantService.GetByID(
		ctx,
		user.TenantID,
	)
	if err != nil {
		return GetMeResponse{}, err
	}

	return GetMeResponse{
		ID:          user.ID,
		Email:       convertor.StringValue(user.Email),
		FirstName:   convertor.StringValue(user.FirstName),
		LastName:    convertor.StringValue(user.LastName),
		PhoneNumber: convertor.StringValue(user.PhoneNumber),

		Tenant: Tenant{
			Name:         tenant.Name,
			BusinessType: tenant.BusinessType,
		},
	}, nil
}
