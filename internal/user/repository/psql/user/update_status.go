package user

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) UpdateStatus(
	ctx context.Context,
	id uint64,
	status string,
) error {

	const op richerror.Op = "UserRepo.UpdateStatus"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE users
			SET status = $1
			WHERE id = $2
			`,
			status,
			id,
		)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateStatus)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateStatus)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrUserNotFound)
	}

	return nil
}
