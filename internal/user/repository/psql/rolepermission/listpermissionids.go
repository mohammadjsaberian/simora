package rolepermission

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) ListPermissionIDs(
	ctx context.Context,
	roleID uint64,
) ([]uint64, error) {

	const op richerror.Op = "RolePermissionRepo.ListPermissionIDs"

	rows, err := r.conn.Connection(ctx).QueryContext(
		ctx,
		`
		SELECT permission_id
		FROM role_permissions
		WHERE role_id = $1
		ORDER BY permission_id
		`,
		roleID,
	)
	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListRolePermission)
	}

	defer rows.Close()

	ids := make([]uint64, 0)

	for rows.Next() {

		var id uint64

		if err := rows.Scan(&id); err != nil {
			return nil, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrListRolePermission)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListRolePermission)
	}

	return ids, nil
}
