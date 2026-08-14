package user

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) GetByTelegramUserID(
	ctx context.Context,
	telegramUserID int64,
) (entity.User, error) {

	const op richerror.Op = "UserRepo.GetByTelegramUserID"

	var user entity.User

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT
				id,
				tenant_id,
				role_id,
				telegram_user_id,
				first_name,
				last_name,
				email,
				phone_number,
				password_hash,
				is_staff,
				is_verified,
				status,
				created_at
			FROM users
			WHERE telegram_user_id = $1
			`,
			telegramUserID,
		).
		Scan(
			&user.ID,
			&user.TenantID,
			&user.RoleID,
			&user.TelegramUserID,
			&user.FirstName,
			&user.LastName,
			&user.Email,
			&user.PhoneNumber,
			&user.PasswordHash,
			&user.IsStaff,
			&user.IsVerified,
			&user.Status,
			&user.CreatedAt,
		)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.User{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrUserNotFound)
	}

	if err != nil {
		return entity.User{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetUser)
	}

	return user, nil
}
