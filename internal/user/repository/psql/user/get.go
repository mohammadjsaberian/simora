package user

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) GetByID(
	ctx context.Context,
	id uint64,
) (entity.User, error) {

	const op richerror.Op = "UserRepo.GetByID"

	log.Printf("[GetByID] looking for user id=%d", id)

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
				status
			FROM users
			WHERE id = $1
			`,
			id,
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
		)

	if errors.Is(err, sql.ErrNoRows) {
		log.Printf("[GetByID] user not found id=%d", id)

		return entity.User{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrUserNotFound)
	}

	if err != nil {
		log.Printf("[GetByID] query failed id=%d err=%v", id, err)

		return entity.User{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetUser)
	}

	log.Printf(
		"[GetByID] user found id=%d tenant_id=%d role_id=%d",
		user.ID,
		user.TenantID,
		user.RoleID,
	)

	return user, nil
}
