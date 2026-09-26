package category

import (
	"context"
	"errors"

	"github.com/lib/pq"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (r *Repository) Create(ctx context.Context, category *entity.Category) error {
	const op = "repository.psql.category.Create"
	const query = `
		INSERT INTO categories (business_id, name)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`

	err := r.conn.Conn().QueryRowContext(ctx, query, category.BusinessID, category.Name).
		Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt)
	if err == nil {
		return nil
	}

	var pgErr *pq.Error
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindAlreadyExists).
			WithMessage(constant.ErrCategoryAlreadyExists)
	}
	return richerror.New(op).
		WithErr(err).
		WithKind(richerror.KindUnexpected).
		WithMessage(constant.ErrCreateCategory)
}
