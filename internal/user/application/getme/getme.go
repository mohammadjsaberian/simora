package getme

import "context"

func (s *Service) GetMe(
	ctx context.Context,
	userID uint64,
) (Response, error) {

	user, err := s.userService.GetByID(
		ctx,
		userID,
	)

	if err != nil {
		return Response{}, err
	}

	tenant, err := s.tenantService.GetByID(
		ctx,
		user.TenantID,
	)

	if err != nil {
		return Response{}, err
	}

	role, err := s.roleService.GetByID(
		ctx,
		user.RoleID,
	)

	if err != nil {
		return Response{}, err
	}

	firstName := ""

	if user.FirstName != nil {
		firstName = *user.FirstName
	}

	lastName := ""

	if user.LastName != nil {
		lastName = *user.LastName
	}

	return Response{

		ID: user.ID,

		Email: user.Email,

		FirstName: firstName,

		LastName: lastName,

		PhoneNumber: user.PhoneNumber,

		Tenant: Tenant{
			ID:   tenant.ID,
			Name: tenant.Name,
			Type: tenant.Type,
		},

		Role: Role{
			ID:   role.ID,
			Name: string(role.Name),
		},
	}, nil
}
