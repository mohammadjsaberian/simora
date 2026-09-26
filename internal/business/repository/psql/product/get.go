package product

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

const selectProduct = `
	SELECT id, business_id, category_id, name, description, unit_price, unit_cost,
		status, created_at, updated_at
	FROM products
`

func scanProduct(scanner interface{ Scan(...any) error }) (*entity.Product, error) {
	var product entity.Product
	err := scanner.Scan(
		&product.ID,
		&product.BusinessID,
		&product.CategoryID,
		&product.Name,
		&product.Description,
		&product.UnitPrice,
		&product.UnitCost,
		&product.Status,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	return &product, err
}

func (r *Repository) GetByID(ctx context.Context, businessID, id uint64) (*entity.Product, error) {
	const op = "repository.psql.product.GetByID"

	product, err := scanProduct(r.conn.Conn().QueryRowContext(
		ctx,
		selectProduct+" WHERE business_id = $1 AND id = $2",
		businessID,
		id,
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindNotFound).
				WithMessage(constant.ErrProductNotFound)
		}

		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetProduct)
	}

	return product, nil
}

func (r *Repository) GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Product, error) {
	const op = "repository.psql.product.GetByBusinessID"

	rows, err := r.conn.Conn().QueryContext(
		ctx,
		selectProduct+" WHERE business_id = $1 ORDER BY created_at DESC, id DESC",
		businessID,
	)
	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListProducts)
	}
	defer rows.Close()

	products := make([]entity.Product, 0)
	for rows.Next() {
		product, scanErr := scanProduct(rows)
		if scanErr != nil {
			return nil, richerror.New(op).
				WithErr(scanErr).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrListProducts)
		}
		products = append(products, *product)
	}
	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListProducts)
	}

	return products, nil
}
