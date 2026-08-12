package user

import (
	"context"
	apikeyv1 "simora/contract/proto/user/v1/apikey"

	"simora/internal/panel/param"
	"simora/pkg/timestamp"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func (c *Client) CreateAPIKey(
	ctx context.Context,
	req param.CreateAPIKeyRequest,
) (
	param.APIKeyResponse,
	error,
) {

	var expiresAt *timestamppb.Timestamp

	if req.ExpiresAt != nil {
		expiresAt = timestamppb.New(
			*req.ExpiresAt,
		)
	}

	resp, err := c.apiKeyClient.Create(
		ctx,
		&apikeyv1.CreateAPIKeyRequest{
			Name:      req.Name,
			ExpiresAt: expiresAt,
		},
	)

	if err != nil {
		return param.APIKeyResponse{}, err
	}

	return param.APIKeyResponse{
		ID:        resp.GetId(),
		Name:      resp.GetName(),
		Key:       resp.GetKey(),
		Status:    resp.GetStatus(),
		ExpiresAt: timestamp.TimestampToAPITimestamp(resp.GetExpiresAt()),
	}, nil
}

func (c *Client) ListAPIKeys(
	ctx context.Context,
) (
	[]param.APIKeyItem,
	error,
) {

	resp, err := c.apiKeyClient.List(
		ctx,
		&apikeyv1.ListAPIKeysRequest{},
	)

	if err != nil {
		return nil, err
	}

	items := make(
		[]param.APIKeyItem,
		0,
		len(resp.GetItems()),
	)

	for _, item := range resp.GetItems() {

		items = append(
			items,
			param.APIKeyItem{
				ID:     item.GetId(),
				Name:   item.GetName(),
				Status: item.GetStatus(),
				ExpiresAt: timestamp.TimestampToAPITimestamp(
					item.GetExpiresAt(),
				),
			},
		)
	}

	return items, nil
}

func (c *Client) GetAPIKey(
	ctx context.Context,
	id uint64,
) (
	param.APIKeyResponse,
	error,
) {

	resp, err := c.apiKeyClient.Get(
		ctx,
		&apikeyv1.GetAPIKeyRequest{
			Id: id,
		},
	)

	if err != nil {
		return param.APIKeyResponse{}, err
	}

	return param.APIKeyResponse{
		ID:     resp.GetId(),
		Name:   resp.GetName(),
		Key:    resp.GetKey(),
		Status: resp.GetStatus(),
		ExpiresAt: timestamp.TimestampToAPITimestamp(
			resp.GetExpiresAt(),
		),
	}, nil
}

func (c *Client) UpdateAPIKey(
	ctx context.Context,
	req param.UpdateAPIKeyRequest,
) (
	param.APIKeyResponse,
	error,
) {

	var expiresAt *timestamppb.Timestamp

	if req.ExpiresAt != nil {
		expiresAt = timestamppb.New(
			*req.ExpiresAt,
		)
	}

	resp, err := c.apiKeyClient.Update(
		ctx,
		&apikeyv1.UpdateAPIKeyRequest{
			Id:        req.ID,
			Name:      req.Name,
			Status:    req.Status,
			ExpiresAt: expiresAt,
		},
	)

	if err != nil {
		return param.APIKeyResponse{}, err
	}

	return param.APIKeyResponse{
		ID:     resp.GetId(),
		Name:   resp.GetName(),
		Key:    resp.GetKey(),
		Status: resp.GetStatus(),
		ExpiresAt: timestamp.TimestampToAPITimestamp(
			resp.GetExpiresAt(),
		),
	}, nil
}

func (c *Client) RevokeAPIKey(
	ctx context.Context,
	id uint64,
) (
	string,
	error,
) {

	resp, err := c.apiKeyClient.Revoke(
		ctx,
		&apikeyv1.RevokeAPIKeyRequest{
			Id: id,
		},
	)

	if err != nil {
		return "", err
	}

	return resp.GetMessage(), nil
}
