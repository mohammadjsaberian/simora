package apikey

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) Revoke(
	ctx context.Context,
	id uint64,
	tenantID uint64,
) error {

	const op richerror.Op = "APIKeyRepo.Revoke"

	result, err := r.conn.Connection(ctx).
		ExecContext(
			ctx,
			`
			UPDATE api_keys
			SET status = 'revoked'
			WHERE id = $1
			  AND tenant_id = $2
			  AND status = 'active'
			`,
			id,
			tenantID,
		)

	if err != nil {

		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateAPIKey)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {

		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrUpdateAPIKey)
	}

	if rowsAffected == 0 {

		return richerror.New(op).
			WithKind(richerror.KindNotFound).
			WithMessage(constant.ErrAPIKeyNotFound)
	}

	return nil
}
