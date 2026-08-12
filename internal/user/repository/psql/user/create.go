package user

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Create(
	ctx context.Context,
	user entity.User,
) (entity.User, error) {

	const op richerror.Op = "UserRepo.Create"

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			INSERT INTO users(
				tenant_id,
				role_id,
				first_name,
				last_name,
				email,
				phone_number,
				password_hash,
				is_staff,
				status
			)
			VALUES(
				$1,$2,$3,$4,$5,$6,$7,$8,$9
			)
			RETURNING id
			`,
			user.TenantID,
			user.RoleID,
			user.FirstName,
			user.LastName,
			user.Email,
			user.PhoneNumber,
			user.PasswordHash,
			user.IsStaff,
			user.Status,
		).
		Scan(&user.ID)

	if err != nil {
		return entity.User{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrCreateUser)
	}

	return user, nil
}
