package apikey

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Update(
	ctx context.Context,
	apiKey entity.APIKey,
	tenantID uint64,
) (entity.APIKey, error) {

	const op richerror.Op = "APIKeyRepo.Update"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE api_keys
			SET
				name = $1,
				status = $2,
				expires_at = $3
			WHERE id = $4
			  AND tenant_id = $5
			`,
			apiKey.Name,
			apiKey.Status,
			apiKey.ExpiresAt,
			apiKey.ID,
			tenantID,
		)

	if err != nil {

		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrUpdateAPIKey)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {

		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected)
	}

	if rowsAffected == 0 {

		return entity.APIKey{},
			richerror.New(op).
				WithKind(richerror.KindNotFound).
				WithMessage(constant.ErrAPIKeyNotFound)
	}

	updated, err := r.GetByID(
		ctx,
		apiKey.ID,
		tenantID,
	)

	if err != nil {
		return entity.APIKey{}, err
	}

	return updated, nil
}
