package permission

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Get(
	ctx context.Context,
	id uint64,
) (entity.Permission, error) {

	const op richerror.Op = "PermissionRepo.Get"

	var permission entity.Permission

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT
				id,
				key,
				service
			FROM permissions
			WHERE id = $1
			`,
			id,
		).
		Scan(
			&permission.ID,
			&permission.Key,
			&permission.Service,
		)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.Permission{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrPermissionNotFound)
	}

	if err != nil {
		return entity.Permission{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetPermission)
	}

	return permission, nil
}
