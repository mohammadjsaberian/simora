package user

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) ExistsByEmail(
	ctx context.Context,
	email string,
) (bool, error) {

	const op richerror.Op = "UserRepo.ExistsByEmail"

	var exists bool

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT EXISTS (
				SELECT 1
				FROM users
				  WHERE email = $1
			)
			`,
			email,
		).
		Scan(&exists)

	if err != nil {
		return false, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrEmailAlreadyExists)
	}

	return exists, nil
}
