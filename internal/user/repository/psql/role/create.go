package role

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Create(
	ctx context.Context,
	role entity.Role,
) (entity.Role, error) {

	const op richerror.Op = "RoleRepo.Create"

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			INSERT INTO roles (
				name,
				description
			)
			VALUES (
				$1,
				$2,
			)
			RETURNING id
			`,
			role.Name,
			role.Description,
		).
		Scan(
			&role.ID,
		)

	if err != nil {
		return entity.Role{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrCreateRole)
	}

	return role, nil
}
