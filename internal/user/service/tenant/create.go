package tenant

import (
	"context"
	"simora/pkg/richerror/constant"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
)

const opCreate richerror.Op = "TenantService.Create"

func (s *Service) Create(
	ctx context.Context,
	name string,
	tenantType entity.TenantBusinessType,
) (entity.Tenant, error) {

	exists, err := s.repo.ExistsByName(ctx, name)
	if err != nil {
		return entity.Tenant{}, err
	}
	if exists {
		return entity.Tenant{}, richerror.New(opCreate).
			WithKind(richerror.KindAlreadyExists).
			WithMessage(constant.ErrTenantAlreadyExists)
	}

	tenant := entity.Tenant{
		Name:         name,
		BusinessType: tenantType,
	}

	createdTenant, err := s.repo.Create(ctx, tenant)
	if err != nil {
		return entity.Tenant{}, err
	}

	return createdTenant, nil
}
