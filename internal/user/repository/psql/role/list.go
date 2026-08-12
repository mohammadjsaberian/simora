package role

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) List(
	ctx context.Context,
) ([]entity.Role, error) {

	const op richerror.Op = "RoleRepo.List"

	rows, err := r.conn.Connection(ctx).
		QueryContext(
			ctx,
			`
			SELECT
				id,
				name,
				description
			FROM roles
			ORDER BY id
			`,
		)

	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListRole)
	}

	defer rows.Close()

	roles := make([]entity.Role, 0)

	for rows.Next() {

		var role entity.Role

		if err := rows.Scan(
			&role.ID,
			&role.Name,
			&role.Description,
		); err != nil {
			return nil, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrListRole)
		}

		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListRole)
	}

	return roles, nil
}
