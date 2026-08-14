package tenant

import (
	"context"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"

	"github.com/lib/pq"
)

func (r *Repository) Create(
	ctx context.Context,
	t entity.Tenant,
) (entity.Tenant, error) {
	const op richerror.Op = "TenantRepo.Create"

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			INSERT INTO tenants (
				name,
				business_type
			)
			VALUES (
				$1,
				$2
			)
			RETURNING
				id,
				status,
				created_at
			`,
			t.Name,
			t.BusinessType,
		).
		Scan(
			&t.ID,
			&t.Status,
			&t.CreatedAt,
		)

	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return entity.Tenant{}, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindAlreadyExists).
				WithMessage(constant.ErrTenantAlreadyExists)
		}

		return entity.Tenant{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrCreateTenant)
	}

	return t, nil
}
