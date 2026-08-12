package apikey

import (
	"context"
	"errors"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (s *Service) Update(
	ctx context.Context,
	apiKey entity.APIKey,
	tenantID uint64,
) (entity.APIKey, error) {

	const op richerror.Op = "ApiKeyService.Update"

	current, err := s.repo.GetByID(
		ctx,
		apiKey.ID,
		tenantID,
	)

	if err != nil {

		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected)
	}

	if current.Name != apiKey.Name {

		_, err := s.repo.GetByTenantAndName(
			ctx,
			current.TenantID,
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
	}

	current.Name = apiKey.Name
	current.ExpiresAt = apiKey.ExpiresAt

	result, err := s.repo.Update(
		ctx,
		current,
		tenantID,
	)

	if err != nil {

		return entity.APIKey{},
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected)
	}

	return result, nil
}
