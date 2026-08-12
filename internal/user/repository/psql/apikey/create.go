package apikey

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Create(
	ctx context.Context,
	apiKey entity.APIKey,
) (entity.APIKey, error) {

	const op richerror.Op = "APIKeyRepo.Create"

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			INSERT INTO api_keys(
				tenant_id,
				name,
				api_key,
				status,
				expires_at
			)
			VALUES($1,$2,$3,$4,$5)
			RETURNING
				id,
				tenant_id,
				name,
				api_key,
				status,
				expires_at
			`,
			apiKey.TenantID,
			apiKey.Name,
			apiKey.Key,
			apiKey.Status,
			apiKey.ExpiresAt,
		).
		Scan(
			&apiKey.ID,
			&apiKey.TenantID,
			&apiKey.Name,
			&apiKey.Key,
			&apiKey.Status,
			&apiKey.ExpiresAt,
		)

	if err != nil {

		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrCreateAPIKey)
	}

	return apiKey, nil
}
