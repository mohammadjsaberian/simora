package user

import (
	"context"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (r *Repository) ExistsByPhoneNumber(
	ctx context.Context,
	tenantID uint64,
	phoneNumber string,
) (bool, error) {

	const op richerror.Op = "UserRepo.ExistsByPhoneNumber"

	var exists bool

	err := r.conn.Connection(ctx).
		QueryRowContext(
			ctx,
			`
			SELECT EXISTS (
				SELECT 1
				FROM users
				WHERE tenant_id = $1
				  AND phone_number = $2
			)
			`,
			tenantID,
			phoneNumber,
		).
		Scan(&exists)

	if err != nil {
		return false, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrPhoneAlreadyExists)
	}

	return exists, nil
}
