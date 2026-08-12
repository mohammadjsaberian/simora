package apikey

import (
	"context"
)

func (s *Service) Revoke(
	ctx context.Context,
	tenantID uint64,
	req RevokeRequest,
) (RevokeResponse, error) {

	if err := req.Validate(); err != nil {
		return RevokeResponse{}, err
	}
	apiKey, _, err := s.apiKeyService.Revoke(
		ctx,
		req.ID,
		tenantID,
	)

	if err != nil {
		return RevokeResponse{}, err
	}

	return RevokeResponse{
		ID:        apiKey.ID,
		Name:      apiKey.Name,
		Status:    apiKey.Status,
		ExpiresAt: apiKey.ExpiresAt,
	}, nil
}
