package category

import (
	"context"

	"simora/internal/business/constant"
	"simora/pkg/richerror"
)

func (r *Repository) Delete(ctx context.Context, businessID, id uint64) error {
	const op = "repository.psql.category.Delete"
	result, err := r.conn.Conn().ExecContext(
		ctx,
		`UPDATE categories SET archived_at = NOW(), updated_at = NOW()
		 WHERE business_id = $1 AND id = $2 AND archived_at IS NULL
		   AND NOT EXISTS (SELECT 1 FROM products WHERE products.business_id = $1 AND products.category_id = $2)`,
		businessID,
		id,
	)
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrDeleteCategory)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrDeleteCategory)
	}
	if count == 0 {
		var exists bool
		if err := r.conn.Conn().QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM categories WHERE business_id = $1 AND id = $2 AND archived_at IS NULL)`,
			businessID, id,
		).Scan(&exists); err == nil && exists {
			return richerror.New(op).
				WithKind(richerror.KindConflict).
				WithMessage(constant.ErrCategoryInUse)
		}
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrCategoryNotFound)
	}
	return nil
}
