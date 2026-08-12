package permission

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Exists(
	ctx context.Context,
	key string,
	service string,
) (bool, error) {

	const op richerror.Op = "PermissionRepo.Exists"

	var exists bool

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT EXISTS (
				SELECT 1
				FROM permissions
				WHERE key = $1
				AND service = $2
			)
			`,
			key,
			service,
		).
		Scan(&exists)

	if err != nil {
		return false, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetPermission)
	}

	return exists, nil
}
