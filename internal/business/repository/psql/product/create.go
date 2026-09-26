package product

import (
	"context"
	"errors"

	"github.com/lib/pq"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (r *Repository) Create(ctx context.Context, product *entity.Product) error {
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
		return classifyCreateError(err)
	}

	return nil
}

func classifyCreateError(err error) error {
	const op = "repository.psql.product.Create"
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return richerror.New(op).WithErr(err).WithKind(richerror.KindInvalid).WithMessage(constant.ErrCategoryNotFound)
		case "23514", "23502", "22003":
			return richerror.New(op).WithErr(err).WithKind(richerror.KindInvalid).WithMessage("product values are invalid")
		case "23505":
			return richerror.New(op).WithErr(err).WithKind(richerror.KindConflict).WithMessage("product conflicts with existing data")
		}
	}
	return richerror.New(op).WithErr(err).WithKind(richerror.KindUnexpected).WithMessage(constant.ErrCreateProduct)
}
