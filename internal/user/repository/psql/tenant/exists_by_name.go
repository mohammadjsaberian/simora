package tenant

import (
	"context"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) ExistsByName(
	ctx context.Context,
	name string,
) (bool, error) {

	const op richerror.Op = "TenantRepo.ExistsByName"

	var exists bool

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT EXISTS(
				SELECT 1
				FROM tenants
				WHERE name = $1
			)
			`,
			name,
		).
		Scan(&exists)

	if err != nil {
		return false, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrCheckTenantExists)
	}

	return exists, nil
}
