package tenant

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Update(
	ctx context.Context,
	t entity.Tenant,
) error {
	const op richerror.Op = "TenantRepo.Update"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE tenants
			SET
				name = $1,
				business_type = $2,
				status = $3
			WHERE id = $4
			`,
			t.Name,
			t.BusinessType,
			t.Status,
			t.ID,
		)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateTenant)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateTenant)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrTenantNotFound)
	}

	return nil
}
