package apikey

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
)

func (s *Service) List(
	ctx context.Context,
	tenantID uint64,
) ([]entity.APIKey, error) {

	const op richerror.Op = "APIKeyService.List"

	apiKeys, err := s.repo.List(
		ctx,
		tenantID,
	)

	if err != nil {

		return nil,
			richerror.New(op).
				WithErr(err).
				WithKind(richerror.KindUnexpected)
	}

	for i := range apiKeys {

		apiKeys[i].Key = ""
	}

	return apiKeys, nil
}
