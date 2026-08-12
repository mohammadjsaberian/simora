package permission

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Update(
	ctx context.Context,
	id uint64,
	key *string,
	service *string,
) error {

	const op richerror.Op = "PermissionRepo.Update"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE permissions
			SET
				key = COALESCE($1, key),
				service = COALESCE($2, service)
			WHERE id = $3
			`,
			key,
			service,
			id,
		)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdatePermission)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdatePermission)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrPermissionNotFound)
	}

	return nil
}
