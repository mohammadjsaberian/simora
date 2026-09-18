package category

import (
	"context"
	"errors"

	"github.com/lib/pq"

	"simora/internal/business/constant"
	"simora/pkg/richerror"
)

func (r *Repository) Delete(ctx context.Context, businessID, id uint64) error {
	const op = "repository.psql.category.Delete"
	result, err := r.conn.Conn().ExecContext(
		ctx,
		`DELETE FROM categories WHERE business_id = $1 AND id = $2`,
		businessID,
		id,
	)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindConflict).
				WithMessage(constant.ErrCategoryInUse)
		}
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
		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrCategoryNotFound)
	}
	return nil
}
