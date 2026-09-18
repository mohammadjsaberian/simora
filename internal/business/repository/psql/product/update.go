package product

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (r *Repository) Update(ctx context.Context, product *entity.Product) error {
	const op = "repository.psql.product.Update"
	const query = `
		UPDATE products
		SET category_id = $1, name = $2, description = $3, unit_price = $4,
			unit_cost = $5, status = $6, updated_at = NOW()
		WHERE business_id = $7 AND id = $8
		RETURNING updated_at
	`

	err := r.conn.Conn().QueryRowContext(
		ctx,
		query,
		product.CategoryID,
		product.Name,
		product.Description,
		product.UnitPrice,
		product.UnitCost,
		product.Status,
		product.BusinessID,
		product.ID,
	).Scan(&product.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindNotFound).
				WithMessage(constant.ErrProductNotFound)
		}

		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateProduct)
	}

	return nil
}
