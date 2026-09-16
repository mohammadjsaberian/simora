package identity

import (
	"context"

	telegramv1 "simora/contract/proto/telegram/v1/user"

	telegramauth "simora/internal/user/application/telegram/identity"

	grpcmapper "simora/pkg/grpc"
)

func (h *Handler) ResolveIdentity(
	ctx context.Context,
	req *telegramv1.ResolveIdentityRequest,
) (*telegramv1.ResolveIdentityResponse, error) {
	if _, err := h.usecase.Resolve(ctx, req.GetTelegramUserId()); err != nil {
		return nil, grpcmapper.FromError(err)
	}

	return &telegramv1.ResolveIdentityResponse{}, nil
}

func (h *Handler) CreateIdentity(
	ctx context.Context,
	req *telegramv1.CreateIdentityRequest,
) (*telegramv1.CreateIdentityResponse, error) {
	businessType, err := grpcmapper.MapTenantBusinessTypeFromProto(
		req.GetBusinessType(),
	)
	if err != nil {
		return nil, grpcmapper.FromError(err)
	}

	_, err = h.usecase.GetOrCreate(
		ctx,
		telegramauth.GetOrCreateRequest{
			TelegramUserID: req.GetTelegramUserId(),
			TenantName:     req.GetTenantName(),
			BusinessType:   businessType,
		},
	)
	if err != nil {
		return nil, grpcmapper.FromError(err)
	}

	return &telegramv1.CreateIdentityResponse{}, nil
}
