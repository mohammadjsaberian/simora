package permission

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Create(
	ctx context.Context,
	permission entity.Permission,
) (entity.Permission, error) {

	const op richerror.Op = "PermissionRepo.Create"

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			INSERT INTO permissions (
				key,
				service
			)
			VALUES (
				$1,
				$2
			)
			RETURNING id
			`,
			permission.Key,
			permission.Service,
		).
		Scan(
			&permission.ID,
		)

	if err != nil {
		return entity.Permission{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrCreatePermission)
	}

	return permission, nil
}
