package product

import (
	"context"

	"simora/internal/business/constant"
	"simora/pkg/richerror"
)

func (r *Repository) Delete(ctx context.Context, businessID, id uint64) error {
	const op = "repository.psql.product.Delete"
	const query = `DELETE FROM products WHERE business_id = $1 AND id = $2`

	result, err := r.conn.Conn().ExecContext(ctx, query, businessID, id)
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrDeleteProduct)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrDeleteProduct)
	}
	if rowsAffected == 0 {
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrProductNotFound)
	}

	return nil
}
