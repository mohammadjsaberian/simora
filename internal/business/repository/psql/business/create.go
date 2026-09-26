package business

import (
	"context"
	"errors"

	"github.com/lib/pq"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (r *Repository) Create(
	ctx context.Context,
	business *entity.Business,
) error {
	const op = "repository.psql.business.Create"

	const query = `
		INSERT INTO businesses (
			tenant_id,
			name,
			business_type,
			business_subtype,
			business_model,
			offering_granularity,
			description,
			country,
			business_stage,
			approximate_size,
			currency,
			timezone,
			setup_completed
		)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING
			id,
			created_at,
			updated_at
	`

	err := r.conn.Conn().QueryRowContext(
		ctx,
		query,
		business.TenantID,
		business.Name,
		business.BusinessType,
		business.BusinessSubtype,
		business.BusinessModel,
		business.Granularity,
		business.Description,
		business.Country,
		business.Stage,
		business.ApproximateSize,
		business.Currency,
		business.Timezone,
		business.SetupCompleted,
	).Scan(
		&business.ID,
		&business.CreatedAt,
		&business.UpdatedAt,
	)

	if err != nil {
		var pgErr *pq.Error

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindAlreadyExists).
				WithMessage(constant.ErrBusinessAlreadyExists)
		}

		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrCreateBusiness)
	}

	return nil
}
