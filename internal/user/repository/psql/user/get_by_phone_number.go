package user

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) GetByPhoneNumber(
	ctx context.Context,
	tenantID uint64,
	phoneNumber string,
) (entity.User, error) {

	const op richerror.Op = "UserRepo.GetByPhoneNumber"
	var user entity.User

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT
				id,
				tenant_id,
				role_id,
				first_name,
				last_name,
				email,
				phone_number,
				password_hash,
				is_staff,
				status
			FROM users
			WHERE tenant_id = $1
			  AND phone_number = $2
			`,
			tenantID,
			phoneNumber,
		).
		Scan(
			&user.ID,
			&user.TenantID,
			&user.RoleID,
			&user.FirstName,
			&user.LastName,
			&user.Email,
			&user.PhoneNumber,
			&user.PasswordHash,
			&user.IsStaff,
			&user.Status,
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
