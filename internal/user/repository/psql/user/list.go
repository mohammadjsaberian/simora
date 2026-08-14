package user

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) List(
	ctx context.Context,
	tenantID uint64,
) ([]entity.User, error) {

	const op richerror.Op = "UserRepo.List"

	rows, err := r.conn.Connection(ctx).QueryContext(
		ctx,
		`
		SELECT
			id,
			tenant_id,
			role_id,
			first_name,
			telegram_user_id,
			last_name,
			email,
			phone_number,
			password_hash,
			is_staff,
			status
		FROM users
		WHERE tenant_id = $1
		ORDER BY id
		`,
		tenantID,
	)
	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListUser)
	}

	defer rows.Close()

	users := make([]entity.User, 0)

	for rows.Next() {

		var user entity.User

		if err := rows.Scan(
			&user.ID,
			&user.TenantID,
			&user.RoleID,
			&user.FirstName,
			&user.TelegramUserID,
			&user.LastName,
			&user.Email,
			&user.PhoneNumber,
			&user.PasswordHash,
			&user.IsStaff,
			&user.Status,
		); err != nil {
			return nil, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrListUser)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListUser)
	}

	return users, nil
}
