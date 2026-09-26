package category

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

const selectCategory = `
	SELECT id, business_id, name, created_at, updated_at, archived_at
	FROM categories
`

func scanCategory(scanner interface{ Scan(...any) error }) (*entity.Category, error) {
	var category entity.Category
	err := scanner.Scan(
		&category.ID,
		&category.BusinessID,
		&category.Name,
		&category.CreatedAt,
		&category.UpdatedAt,
		&category.ArchivedAt,
	)
	return &category, err
}

func (r *Repository) GetByID(ctx context.Context, businessID, id uint64) (*entity.Category, error) {
	const op = "repository.psql.category.GetByID"
	category, err := scanCategory(r.conn.Conn().QueryRowContext(
		ctx,
		selectCategory+" WHERE business_id = $1 AND id = $2 AND archived_at IS NULL",
		businessID,
		id,
	))
	if err == nil {
		return category, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrCategoryNotFound)
	}
	return nil, richerror.New(op).
		WithErr(err).
		WithKind(richerror.KindUnexpected).
		WithMessage(constant.ErrGetCategory)
}

func (r *Repository) GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Category, error) {
	const op = "repository.psql.category.GetByBusinessID"
	rows, err := r.conn.Conn().QueryContext(
		ctx,
		selectCategory+" WHERE business_id = $1 AND archived_at IS NULL ORDER BY name, id",
		businessID,
	)
	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListCategories)
	}
	defer rows.Close()

	categories := make([]entity.Category, 0)
	for rows.Next() {
		category, scanErr := scanCategory(rows)
		if scanErr != nil {
			return nil, richerror.New(op).
				WithErr(scanErr).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrListCategories)
		}
		categories = append(categories, *category)
	}
	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListCategories)
	}
	return categories, nil
}
