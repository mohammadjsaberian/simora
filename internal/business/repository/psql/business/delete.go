package business

import (
	"context"

	"simora/internal/business/constant"
	"simora/pkg/richerror"
)

func (r *Repository) Delete(
	ctx context.Context,
	id uint64,
) error {
	const op = "repository.psql.business.Delete"

	const query = `
		DELETE FROM businesses
		WHERE id = $1
	`

	result, err := r.conn.Conn().ExecContext(
		ctx,
		query,
		id,
	)

	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrDeleteBusiness)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrDeleteBusiness)
	}

	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrBusinessNotFound)
	}

	return nil
}
