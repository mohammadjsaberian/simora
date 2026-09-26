package business

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/business/constant"
	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (r *Repository) GetByTenantID(
	ctx context.Context,
	tenantID uint64,
) (*entity.Business, error) {
	const op = "repository.psql.business.GetByTenantID"

	const query = `
		SELECT
			id,
			tenant_id,
			name,
			business_type,
			business_subtype,
			COALESCE(business_model, ''),
			offering_granularity,
			description,
			country,
			business_stage,
			approximate_size,
			currency,
			timezone,
			setup_completed,
			created_at,
			updated_at
		FROM businesses
		WHERE tenant_id = $1
	`

	var business entity.Business

	err := r.conn.Conn().QueryRowContext(
		ctx,
		query,
		tenantID,
	).Scan(
		&business.ID,
		&business.TenantID,
		&business.Name,
		&business.BusinessType,
		&business.BusinessSubtype,
		&business.BusinessModel,
		&business.Granularity,
		&business.Description,
		&business.Country,
		&business.Stage,
		&business.ApproximateSize,
		&business.Currency,
		&business.Timezone,
		&business.SetupCompleted,
		&business.CreatedAt,
		&business.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindNotFound).
				WithMessage(constant.ErrBusinessNotFound)
		}

		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetBusiness)
	}

	return &business, nil
}
