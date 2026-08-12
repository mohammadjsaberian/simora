package tenant

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Delete(
	ctx context.Context,
	id uint64,
) error {

	const op richerror.Op = "TenantRepo.Delete"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			DELETE FROM tenants
			WHERE id = $1
			`,
			id,
		)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrDeleteTenant)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrDeleteTenant)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrTenantNotFound)
	}

	return nil
}
