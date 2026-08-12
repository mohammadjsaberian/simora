package tenant

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) GetByID(
	ctx context.Context,
	id uint64,
) (entity.Tenant, error) {

	const op richerror.Op = "TenantRepo.Get"

	var t entity.Tenant

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT
				id,
				name,
				type,
				status,
				created_at
			FROM tenants
			WHERE id = $1
			`,
			id,
		).
		Scan(
			&t.ID,
			&t.Name,
			&t.Type,
			&t.Status,
			&t.CreatedAt,
		)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.Tenant{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrTenantNotFound)
	}

	if err != nil {
		return entity.Tenant{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetTenant)
	}

	return t, nil
}
