package telegram

import (
	"context"

	telegramv1 "simora/contract/proto/telegram/v1/user"

	telegramauth "simora/internal/user/application/telegram/auth"

	grpcmapper "simora/pkg/grpc"
)

func (h *Handler) GetOrCreateIdentity(
	ctx context.Context,
	req *telegramv1.GetOrCreateIdentityRequest,
) (*telegramv1.GetOrCreateIdentityResponse, error) {

	if req.GetTenantName() == "" {
		result, err := h.usecase.Resolve(ctx, req.GetTelegramUserId())
		if err != nil {
			return nil, grpcmapper.FromError(err)
		}

		return &telegramv1.GetOrCreateIdentityResponse{
			AccessToken: result.AccessToken,
		}, nil
	}

	businessType, err := grpcmapper.MapTenantBusinessTypeFromProto(
		req.GetBusinessType(),
	)
	if err != nil {
		return nil, grpcmapper.FromError(err)
	}

	result, err := h.usecase.GetOrCreate(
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

	return &telegramv1.GetOrCreateIdentityResponse{
		AccessToken: result.AccessToken,
	}, nil
}
