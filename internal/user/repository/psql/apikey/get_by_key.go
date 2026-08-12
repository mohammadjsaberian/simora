package apikey

import (
	"context"
	"database/sql"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) GetByKey(
	ctx context.Context,
	key string,
) (entity.APIKey, error) {

	const op richerror.Op = "APIKeyRepo.GetByKey"

	var apiKey entity.APIKey

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT
				id,
				tenant_id,
				name,
				key,
				status,
				expires_at
			FROM api_keys
			WHERE key = $1
			`,
			key,
		).
		Scan(
			&apiKey.ID,
			&apiKey.TenantID,
			&apiKey.Name,
			&apiKey.Key,
			&apiKey.Status,
			&apiKey.ExpiresAt,
		)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.APIKey{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrAPIKeyNotFound)
	}

	if err != nil {
		return entity.APIKey{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrGetAPIKey)
	}

	return apiKey, nil
}
