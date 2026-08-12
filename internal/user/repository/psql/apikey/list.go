package apikey

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) List(
	ctx context.Context,
	tenantID uint64,
) ([]entity.APIKey, error) {

	const op richerror.Op = "APIKeyRepo.List"

	rows, err := r.conn.Connection(ctx).
		QueryContext(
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
			ORDER BY id
			`,
			tenantID,
		)

	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListAPIKey)
	}

	defer rows.Close()

	result := make([]entity.APIKey, 0)

	for rows.Next() {

		var apiKey entity.APIKey

		err := rows.Scan(
			&apiKey.ID,
			&apiKey.TenantID,
			&apiKey.Name,
			&apiKey.Key,
			&apiKey.Status,
			&apiKey.ExpiresAt,
		)

		if err != nil {
			return nil, richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected).
				WithMessage(constant.ErrListAPIKey)
		}

		result = append(result, apiKey)
	}

	if err := rows.Err(); err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrListAPIKey)
	}

	return result, nil
}
