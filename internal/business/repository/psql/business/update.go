package business

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (r *Repository) Update(
	ctx context.Context,
	business *entity.Business,
) error {
	const op = "repository.psql.business.Update"

	const query = `
		UPDATE businesses
		SET
			name = $1,
			business_type = $2,
			business_subtype = $3,
			description = $4,
			country = $5,
			currency = $6,
			timezone = $7,
			setup_completed = $8,
			updated_at = NOW()
		WHERE id = $9
		RETURNING updated_at
	`

	err := r.conn.Conn().QueryRowContext(
		ctx,
		query,
		business.Name,
		business.BusinessType,
		business.BusinessSubtype,
		business.Description,
		business.Country,
		business.Currency,
		business.Timezone,
		business.SetupCompleted,
		business.ID,
	).Scan(
		&business.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindNotFound).
				WithMessage(constant.ErrBusinessNotFound)
		}

		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateBusiness)
	}

	return nil
}
