package getme

import (
	"context"

	telegramv1 "simora/contract/proto/telegram/v1/user"
	commonv1 "simora/contract/proto/user/v1/common"

	getmeuc "simora/internal/user/application/telegram/getme"

	"simora/pkg/convertor"
	grpcmapper "simora/pkg/grpc"
)

func (h *Handler) GetMe(
	ctx context.Context,
	req *telegramv1.GetMeRequest,
) (*telegramv1.GetMeResponse, error) {

	result, err := h.usecase.GetMe(
		ctx,
		getmeuc.GetMeRequest{
			TelegramUserID: req.GetTelegramUserId(),
		},
	)
	if err != nil {
		return nil, grpcmapper.FromError(err)
	}

	return &telegramv1.GetMeResponse{
		Id:          int64(result.ID),
		Email:       convertor.StringPtr(result.Email),
		FirstName:   convertor.StringPtr(result.FirstName),
		LastName:    convertor.StringPtr(result.LastName),
		PhoneNumber: convertor.StringPtr(result.PhoneNumber),

		Tenant: &commonv1.Tenant{
			Name: result.Tenant.Name,
			BusinessType: grpcmapper.MapTenantBusinessTypeToProto(
				result.Tenant.BusinessType,
			),
		},
	}, nil
}
