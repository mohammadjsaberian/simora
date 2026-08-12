package user

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Update(
	ctx context.Context,
	id uint64,
	firstName *string,
	lastName *string,
	email *string,
	phoneNumber *string,
	roleID *uint64,
) error {

	const op richerror.Op = "UserRepo.Update"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE users
			SET
				first_name = COALESCE($1, first_name),
				last_name = COALESCE($2, last_name),
				email = COALESCE($3, email),
				phone_number = COALESCE($4, phone_number),
				role_id = COALESCE($5, role_id)
			WHERE id = $6
			`,
			firstName,
			lastName,
			email,
			phoneNumber,
			roleID,
			id,
		)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateUser)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateUser)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrUserNotFound)
	}

	return nil
}
