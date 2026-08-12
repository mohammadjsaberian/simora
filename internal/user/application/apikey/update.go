package apikey

import (
	"context"

	"simora/internal/user/entity"
)

func (s *Service) Update(
	ctx context.Context,
	tenantID uint64,
	req UpdateRequest,
) (UpdateResponse, error) {

	if err := req.Validate(); err != nil {
		return UpdateResponse{}, err
	}

	apiKey := entity.APIKey{
		ID:     req.ID,
		Name:   req.Name,
		Status: req.Status,
	}

	if req.ExpiresAt != nil {
		apiKey.ExpiresAt = req.ExpiresAt
	}

	result, err := s.apiKeyService.Update(
		ctx,
		apiKey,
		tenantID,
	)

	if err != nil {
		return UpdateResponse{}, err
	}

	return UpdateResponse{
		ID:        result.ID,
		Name:      result.Name,
		Status:    result.Status,
		Key:       result.Key,
		ExpiresAt: result.ExpiresAt,
	}, nil
}
