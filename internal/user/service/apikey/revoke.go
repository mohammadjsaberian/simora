package apikey

import (
	"context"
	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"fmt"
)

func (s *Service) Revoke(
	ctx context.Context,
	id uint64,
	tenantID uint64,
) (entity.APIKey, string, error) {

	const op richerror.Op = "APIKeyService.Revoke"

	apiKey, err := s.repo.GetByID(
		ctx,
		id,
		tenantID,
	)

	if err != nil {

		return entity.APIKey{}, fmt.Sprintf("NOT OK"),
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected)
	}

	if apiKey.Status == entity.RevokedAPIKey {

		return apiKey, fmt.Sprintf("NOT OK"), richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected)
	}

	err = s.repo.Revoke(
		ctx,
		apiKey.ID,
		apiKey.TenantID,
	)

	if err != nil {

		return entity.APIKey{}, fmt.Sprintf("NOT OK"),
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected)
	}

	apiKey.Status = entity.RevokedAPIKey

	return apiKey, fmt.Sprintf("OK"), nil
}
