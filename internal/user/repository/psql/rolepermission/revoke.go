package rolepermission

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Revoke(
	ctx context.Context,
	roleID uint64,
	permissionID uint64,
) error {

	const op richerror.Op = "RolePermissionRepo.Revoke"

	result, err := r.conn.Connection(ctx).ExecContext(
		ctx,
		`
		DELETE
		FROM role_permissions
		WHERE
			role_id = $1
		AND permission_id = $2
		`,
		roleID,
		permissionID,
	)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrRemovePermission)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrRemovePermission)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrRolePermissionNotFound)
	}

	return nil
}
