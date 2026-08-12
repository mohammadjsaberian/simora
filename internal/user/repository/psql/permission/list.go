package permission

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) List(
	ctx context.Context,
) ([]entity.Permission, error) {

	const op richerror.Op = "PermissionRepo.List"

	rows, err := r.conn.Connection(ctx).
		QueryContext(
			ctx,
			`
			SELECT
				id,
				key,
				service
			FROM permissions
			ORDER BY service, key
			`,
		)

	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListPermission)
	}

	defer rows.Close()

	permissions := make([]entity.Permission, 0)

	for rows.Next() {

		var permission entity.Permission

		if err := rows.Scan(
			&permission.ID,
			&permission.Key,
			&permission.Service,
		); err != nil {
			return nil, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrListPermission)
		}

		permissions = append(permissions, permission)
	}

	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListPermission)
	}

	return permissions, nil
}
