package tenant

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) List(
	ctx context.Context,
) ([]entity.Tenant, error) {
	const op richerror.Op = "TenantRepo.List"

	rows, err := r.conn.Connection(ctx).QueryContext(
		ctx,
		`
		SELECT
			id,
			name,
			business_type,
			status,
			created_at
		FROM tenants
		ORDER BY id
		`,
	)
	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListTenant)
	}
	defer rows.Close()

	tenants := make([]entity.Tenant, 0)

	for rows.Next() {
		var t entity.Tenant

		if err := rows.Scan(
			&t.ID,
			&t.Name,
			&t.BusinessType,
			&t.Status,
			&t.CreatedAt,
		); err != nil {
			return nil, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrListTenant)
		}

		tenants = append(tenants, t)
	}

	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListTenant)
	}

	return tenants, nil
}
