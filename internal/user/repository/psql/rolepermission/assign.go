package rolepermission

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Assign(
	ctx context.Context,
	roleID uint64,
	permissionID uint64,
) error {

	const op richerror.Op = "RolePermissionRepo.Assign"

	_, err := r.conn.Connection(ctx).ExecContext(
		ctx,
		`
		INSERT INTO role_permissions (
			role_id,
			permission_id
		)
		VALUES (
			$1,
			$2
		)
		ON CONFLICT DO NOTHING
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

	return nil
}
