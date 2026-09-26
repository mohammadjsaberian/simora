package business

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) Create(
	ctx context.Context,
	business *entity.Business,
) error {
	return s.repository.Create(ctx, business)
}
