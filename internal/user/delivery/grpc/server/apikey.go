package server

import (
	"context"
	"time"

	apikeyv1 "simora/contract/proto/user/v1/apikey"

	param "simora/internal/user/application/apikey"
	"simora/internal/user/entity"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Server) Create(
	ctx context.Context,
	req *apikeyv1.CreateAPIKeyRequest,
) (*apikeyv1.CreateAPIKeyResponse, error) {

	tenantID, err := TenantIDFromContext(ctx)

	if err != nil {
		return nil, s.grpcError(err)
	}

	appReq := param.CreateRequest{

		Name: req.GetName(),
	}

	if req.GetExpiresAt() != nil {

		t := req.GetExpiresAt().AsTime()

		appReq.ExpiresAt = &t
	}

	if err := appReq.Validate(); err != nil {

		return nil, s.grpcError(err)
	}

	result, err := s.apiKeyUC.Create(
		ctx,
		tenantID,
		appReq,
	)

	if err != nil {
		return nil, s.grpcError(err)
	}

	return &apikeyv1.CreateAPIKeyResponse{

		Id: result.ID,

		Name: result.Name,

		Key: result.Key,

		Status: string(result.Status),

		ExpiresAt: toTimestamp(result.ExpiresAt),
	}, nil
}
func (s *Server) Update(
	ctx context.Context,
	req *apikeyv1.UpdateAPIKeyRequest,
) (*apikeyv1.UpdateAPIKeyResponse, error) {

	tenantID, err := TenantIDFromContext(ctx)

	if err != nil {
		return nil, s.grpcError(err)
	}

	appReq := param.UpdateRequest{
		ID: req.GetId(),

		Name: req.GetName(),

		Status: entity.Status(
			req.GetStatus(),
		),
	}

	if req.GetExpiresAt() != nil {

		t := req.GetExpiresAt().AsTime()

		appReq.ExpiresAt = &t
	}

	result, err := s.apiKeyUC.Update(
		ctx,
		tenantID,
		appReq,
	)

	if err != nil {
		return nil, s.grpcError(err)
	}

	return &apikeyv1.UpdateAPIKeyResponse{
		Id:        result.ID,
		Name:      result.Name,
		Key:       result.Key,
		Status:    string(result.Status),
		ExpiresAt: toTimestamp(result.ExpiresAt),
	}, nil
}

func (s *Server) Get(
	ctx context.Context,
	req *apikeyv1.GetAPIKeyRequest,
) (*apikeyv1.GetAPIKeyResponse, error) {

	tenantID, err := TenantIDFromContext(ctx)

	if err != nil {
		return nil, s.grpcError(err)
	}

	appReq := param.GetRequest{
		ID: req.GetId(),
	}

	result, err := s.apiKeyUC.Get(
		ctx,
		tenantID,
		appReq,
	)

	if err != nil {
		return nil, s.grpcError(err)
	}

	return &apikeyv1.GetAPIKeyResponse{
		Id:        result.ID,
		Name:      result.Name,
		Key:       result.Key,
		Status:    string(result.Status),
		ExpiresAt: toTimestamp(result.ExpiresAt),
	}, nil
}

func (s *Server) List(
	ctx context.Context,
	req *apikeyv1.ListAPIKeysRequest,
) (*apikeyv1.ListAPIKeysResponse, error) {

	tenantID, err := TenantIDFromContext(ctx)

	if err != nil {
		return nil, s.grpcError(err)
	}

	result, err := s.apiKeyUC.List(
		ctx,
		tenantID,
		param.ListRequest{},
	)

	if err != nil {
		return nil, s.grpcError(err)
	}

	items := make([]*apikeyv1.APIKeyItem, 0, len(result.Items))

	for _, item := range result.Items {

		items = append(
			items,
			&apikeyv1.APIKeyItem{

				Id: item.ID,

				Name: item.Name,

				Status: string(item.Status),

				ExpiresAt: toTimestamp(item.ExpiresAt),
			},
		)
	}

	return &apikeyv1.ListAPIKeysResponse{

		Items: items,
	}, nil
}
func (s *Server) Revoke(
	ctx context.Context,
	req *apikeyv1.RevokeAPIKeyRequest,
) (*apikeyv1.RevokeAPIKeyResponse, error) {

	tenantID, err := TenantIDFromContext(ctx)

	if err != nil {
		return nil, s.grpcError(err)
	}

	appReq := param.RevokeRequest{
		ID: req.GetId(),
	}

	_, err = s.apiKeyUC.Revoke(
		ctx,
		tenantID,
		appReq,
	)

	if err != nil {
		return nil, s.grpcError(err)
	}

	return &apikeyv1.RevokeAPIKeyResponse{
		Message: "API key revoked successfully",
	}, nil
}

func toTimestamp(
	t *time.Time,
) *timestamppb.Timestamp {

	if t == nil {
		return nil
	}

	return timestamppb.New(*t)
}
