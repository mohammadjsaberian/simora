package product

import (
	"context"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (r *Repository) Create(ctx context.Context, product *entity.Product) error {
	const op = "repository.psql.product.Create"
	const query = `
		INSERT INTO products (
			business_id, category_id, name, description, unit_price, unit_cost, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	err := r.conn.Conn().QueryRowContext(
		ctx,
		query,
		product.BusinessID,
		product.CategoryID,
		product.Name,
		product.Description,
		product.UnitPrice,
		product.UnitCost,
		product.Status,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrCreateProduct)
	}

	return nil
}
