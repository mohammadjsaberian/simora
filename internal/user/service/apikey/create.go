package apikey

import (
	"context"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (s *Service) Create(
	ctx context.Context,
	apiKey entity.APIKey,
) (entity.APIKey, error) {

	const op richerror.Op = "ApiKeyService.Create"

	_, err := s.repo.GetByTenantAndName(
		ctx,
		apiKey.TenantID,
		apiKey.Name,
	)

	if err == nil {

		return entity.APIKey{},
			richerror.New(op).
				WithErr(
					errors.New(constant.ErrDuplicateAPIKeyName),
				).
				WithKind(richerror.KindAlreadyExists)
	}

	if !richerror.IsKind(err, richerror.KindNotFound) {
		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected)
	}

	apiKey.Key = s.GenerateKey()
	apiKey.Status = entity.ActiveAPIKey

	result, err := s.repo.Create(
		ctx,
		apiKey,
	)

	if err != nil {
		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected)
	}

	return result, nil
}
