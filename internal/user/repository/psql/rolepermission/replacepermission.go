package rolepermission

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) ReplacePermissions(
	ctx context.Context,
	roleID uint64,
	permissionIDs []uint64,
) error {

	const op richerror.Op = "RolePermissionRepo.ReplacePermissions"

	conn := r.conn.Connection(ctx)

	_, err := conn.ExecContext(
		ctx,
		`
		DELETE FROM role_permissions
		WHERE role_id = $1
		`,
		roleID,
	)
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrAssignPermission)
	}

	for _, permissionID := range permissionIDs {

		_, err = conn.ExecContext(
			ctx,
			`
			INSERT INTO role_permissions(
				role_id,
				permission_id
			)
			VALUES ($1, $2)
			`,
			roleID,
			permissionID,
		)
		if err != nil {
			return richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrAssignPermission)
		}
	}

	return nil
}
