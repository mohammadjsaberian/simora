package apikey

import (
	"context"
)

func (s *Service) Get(
	ctx context.Context,
	tenantID uint64,
	req GetRequest,
) (GetResponse, error) {

	if err := req.Validate(); err != nil {
		return GetResponse{}, err
	}

	apiKey, err := s.apiKeyService.GetByID(
		ctx,
		req.ID,
		tenantID,
	)

	if err != nil {
		return GetResponse{}, err
	}

	return GetResponse{
		ID:        apiKey.ID,
		Name:      apiKey.Name,
		Key:       apiKey.Key,
		Status:    apiKey.Status,
		ExpiresAt: apiKey.ExpiresAt,
	}, nil
}
