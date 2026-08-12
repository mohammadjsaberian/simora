package role

import (
	"context"

	"simora/internal/user/entity"
)

func (s *Service) GetByName(
	ctx context.Context,
	name entity.RoleName,
) (entity.Role, error) {

	return s.repo.GetByName(ctx, name)
}
