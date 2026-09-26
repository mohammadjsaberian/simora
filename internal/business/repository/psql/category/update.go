package category

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (r *Repository) Update(ctx context.Context, category *entity.Category) error {
	const op = "repository.psql.category.Update"
	const query = `
		UPDATE categories
		SET name = $1, updated_at = NOW()
		WHERE business_id = $2 AND id = $3
		RETURNING updated_at
	`
	err := r.conn.Conn().QueryRowContext(ctx, query, category.Name, category.BusinessID, category.ID).
		Scan(&category.UpdatedAt)
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrCategoryNotFound)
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
		WithMessage(constant.ErrUpdateCategory)
}
