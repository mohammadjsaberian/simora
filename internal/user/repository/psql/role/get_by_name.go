package role

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) GetByName(
	ctx context.Context,
	name entity.RoleName,
) (entity.Role, error) {

	const op richerror.Op = "RoleRepo.GetByName"

	var role entity.Role

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT
				id,
				name,
				description
			FROM roles
			  WHERE name = $1
			`,
			name,
		).
		Scan(
			&role.ID,
			&role.Name,
			&role.Description,
		)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.Role{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrRoleNotFound)
	}

	if err != nil {
		return entity.Role{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetRole)
	}

	return role, nil
}
