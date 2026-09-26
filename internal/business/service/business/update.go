package business

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) Update(
	ctx context.Context,
	business *entity.Business,
) error {
	return s.repository.Update(ctx, business)
}
