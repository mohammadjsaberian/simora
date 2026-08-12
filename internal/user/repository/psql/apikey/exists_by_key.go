package apikey

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) ExistsByKey(
	ctx context.Context,
	key string,
) (bool, error) {

	const op richerror.Op = "APIKeyRepo.ExistsByKey"

	var exists bool

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT EXISTS(
				SELECT 1
				FROM api_keys
				WHERE key = $1
			)
			`,
			key,
		).
		Scan(&exists)

	if err != nil {
		return false, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrAPIKeyAlreadyExists)
	}

	return exists, nil
}
