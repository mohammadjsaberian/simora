package apikey

import (
	"context"
	"time"

	apikeyv1 "simora/contract/proto/user/v1/apikey"

	param "simora/internal/user/application/apikey"
	"simora/internal/user/entity"

	grpcpkg "simora/pkg/grpc"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func (h *Handler) Create(
	ctx context.Context,
	req *apikeyv1.CreateAPIKeyRequest,
) (*apikeyv1.CreateAPIKeyResponse, error) {

	tenantID, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil {
		return nil, grpcpkg.Unauthenticated(err.Error())
	}

	appReq := param.CreateRequest{
		Name: req.GetName(),
	}

	if req.GetExpiresAt() != nil {
		t := req.GetExpiresAt().AsTime()
		appReq.ExpiresAt = &t
	}

	if err := appReq.Validate(); err != nil {
		return nil, grpcpkg.FromError(err)
	}

	result, err := h.apiKeyUC.Create(
		ctx,
		tenantID,
		appReq,
	)
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}

	return &apikeyv1.CreateAPIKeyResponse{
		Id:        result.ID,
		Name:      result.Name,
		Key:       result.Key,
		Status:    string(result.Status),
		ExpiresAt: toTimestamp(result.ExpiresAt),
	}, nil
}

func (h *Handler) Update(
	ctx context.Context,
	req *apikeyv1.UpdateAPIKeyRequest,
) (*apikeyv1.UpdateAPIKeyResponse, error) {

	tenantID, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil {
		return nil, grpcpkg.Unauthenticated(err.Error())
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

	if err := appReq.Validate(); err != nil {
		return nil, grpcpkg.FromError(err)
	}

	result, err := h.apiKeyUC.Update(
		ctx,
		tenantID,
		appReq,
	)
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}

	return &apikeyv1.UpdateAPIKeyResponse{
		Id:        result.ID,
		Name:      result.Name,
		Status:    string(result.Status),
		ExpiresAt: toTimestamp(result.ExpiresAt),
	}, nil
}

func (h *Handler) Get(
	ctx context.Context,
	req *apikeyv1.GetAPIKeyRequest,
) (*apikeyv1.GetAPIKeyResponse, error) {

	tenantID, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil {
		return nil, grpcpkg.Unauthenticated(err.Error())
	}

	appReq := param.GetRequest{
		ID: req.GetId(),
	}

	result, err := h.apiKeyUC.Get(
		ctx,
		tenantID,
		appReq,
	)
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}

	return &apikeyv1.GetAPIKeyResponse{
		Id:        result.ID,
		Name:      result.Name,
		Status:    string(result.Status),
		ExpiresAt: toTimestamp(result.ExpiresAt),
	}, nil
}

func (h *Handler) List(
	ctx context.Context,
	req *apikeyv1.ListAPIKeysRequest,
) (*apikeyv1.ListAPIKeysResponse, error) {

	tenantID, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil {
		return nil, grpcpkg.Unauthenticated(err.Error())
	}

	result, err := h.apiKeyUC.List(
		ctx,
		tenantID,
		param.ListRequest{},
	)
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}

	items := make([]*apikeyv1.APIKeyItem, 0, len(result.Items))

	for _, item := range result.Items {
		items = append(
			items,
			&apikeyv1.APIKeyItem{
				Id:        item.ID,
				Name:      item.Name,
				Status:    string(item.Status),
				ExpiresAt: toTimestamp(item.ExpiresAt),
			},
		)
	}

	return &apikeyv1.ListAPIKeysResponse{
		Items: items,
	}, nil
}

func (h *Handler) Revoke(
	ctx context.Context,
	req *apikeyv1.RevokeAPIKeyRequest,
) (*apikeyv1.RevokeAPIKeyResponse, error) {

	tenantID, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil {
		return nil, grpcpkg.Unauthenticated(err.Error())
	}

	appReq := param.RevokeRequest{
		ID: req.GetId(),
	}

	_, err = h.apiKeyUC.Revoke(
		ctx,
		tenantID,
		appReq,
	)
	if err != nil {
		return nil, grpcpkg.FromError(err)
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
