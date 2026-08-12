package apikey

import (
	"context"
)

func (s *Service) List(
	ctx context.Context,
	tenantID uint64,
	req ListRequest,
) (ListResponse, error) {
	_ = req

	apiKeys, err := s.apiKeyService.List(
		ctx,
		tenantID,
	)

	if err != nil {
		return ListResponse{}, err
	}

	items := make([]ListItem, 0, len(apiKeys))

	for _, apiKey := range apiKeys {

		items = append(items, ListItem{
			ID:        apiKey.ID,
			Name:      apiKey.Name,
			Status:    apiKey.Status,
			ExpiresAt: apiKey.ExpiresAt,
		})
	}

	return ListResponse{
		Items: items,
	}, nil
}
