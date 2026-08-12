package apikey

import (
	"context"
	"database/sql"
	"simora/pkg/richerror"

	"simora/internal/user/entity"
	"simora/pkg/richerror/constant"
)

func (r *Repository) GetByTenantAndName(
	ctx context.Context,
	tenantID uint64,
	name string,
) (entity.APIKey, error) {

	const op richerror.Op = "APIKeyRepo.GetByTenantAndName"

	var apiKey entity.APIKey

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT
				id,
				tenant_id,
				name,
				api_key,
				status,
				expires_at
			FROM api_keys
			WHERE tenant_id = $1
			  AND name = $2
			`,
			tenantID,
			name,
		).
		Scan(
			&apiKey.ID,
			&apiKey.TenantID,
			&apiKey.Name,
			&apiKey.Key,
			&apiKey.Status,
			&apiKey.ExpiresAt,
		)

	if err == sql.ErrNoRows {

		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindNotFound).
				WithMessage(
					constant.ErrAPIKeyNotFound,
				)
	}

	if err != nil {

		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(
					constant.ErrGetAPIKey,
				)
	}

	return apiKey, nil
}
