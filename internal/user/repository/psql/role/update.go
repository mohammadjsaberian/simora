package role

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Update(
	ctx context.Context,
	id uint64,
	name *string,
	description *string,
) error {

	const op richerror.Op = "RoleRepo.Update"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE roles
			SET
				name = COALESCE($1, name),
				description = COALESCE($2, description)
			WHERE id = $3
			`,
			name,
			description,
			id,
		)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateRole)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateRole)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrRoleNotFound)
	}

	return nil
}
