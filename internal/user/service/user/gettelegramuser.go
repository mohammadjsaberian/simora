package user

import (
	"context"

	"simora/internal/user/entity"
)

func (s *Service) GetByTelegramUserID(
	ctx context.Context,
	telegramUserID int64,
) (entity.User, error) {

	return s.repo.GetByTelegramUserID(
		ctx,
		telegramUserID,
	)
}
