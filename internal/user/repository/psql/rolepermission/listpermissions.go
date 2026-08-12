package rolepermission

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) ListPermissions(
	ctx context.Context,
	roleID uint64,
) ([]entity.Permission, error) {

	const op richerror.Op = "RolePermissionRepo.ListPermissions"

	rows, err := r.conn.Connection(ctx).QueryContext(
		ctx,
		`
		SELECT
			p.id,
			p.key,
			p.service
		FROM permissions p
		INNER JOIN role_permissions rp
			ON rp.permission_id = p.id
		WHERE rp.role_id = $1
		ORDER BY p.service, p.key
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
				WithMessage(constant.ErrListRolePermission)
		}

		permissions = append(permissions, permission)
	}

	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListRolePermission)
	}

	return permissions, nil
}
