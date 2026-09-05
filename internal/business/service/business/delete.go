package business

import "context"

func (s *Service) Delete(
	ctx context.Context,
	id uint64,
) error {
	return s.repository.Delete(ctx, id)
}
