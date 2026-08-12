package apikey

import (
	"context"

	"simora/internal/user/entity"
)

func (s *Service) Create(
	ctx context.Context,
	tenantID uint64,
	req CreateRequest,
) (CreateResponse, error) {

	if err := req.Validate(); err != nil {
		return CreateResponse{}, err
	}

	apiKey, err := s.apiKeyService.Create(
		ctx,
		entity.APIKey{
			TenantID:  tenantID,
			Name:      req.Name,
			ExpiresAt: req.ExpiresAt,
		},
	)

	if err != nil {
		return CreateResponse{}, err
	}

	return CreateResponse{
		ID:        apiKey.ID,
		Name:      apiKey.Name,
		Key:       apiKey.Key,
		Status:    apiKey.Status,
		ExpiresAt: apiKey.ExpiresAt,
	}, nil
}
