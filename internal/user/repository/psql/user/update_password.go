package user

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) UpdatePassword(
	ctx context.Context,
	id uint64,
	passwordHash string,
) error {

	const op richerror.Op = "UserRepo.UpdatePassword"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE users
			SET password_hash = $1
			WHERE id = $2
			`,
			passwordHash,
			id,
		)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdatePassword)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdatePassword)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrUserNotFound)
	}

	return nil
}
