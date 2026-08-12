package user

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) UpdateIsStaff(
	ctx context.Context,
	id uint64,
	isStaff bool,
) error {

	const op richerror.Op = "UserRepo.UpdateIsStaff"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE users
			SET is_staff = $1
			WHERE id = $2
			`,
			isStaff,
			id,
		)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateStaff)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateStaff)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrUserNotFound)
	}

	return nil
}
