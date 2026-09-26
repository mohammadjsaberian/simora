package workspace

import (
	"context"

	workspacev1 "simora/contract/proto/business/v1/workspace"
	businessapp "simora/internal/business/application/business"
	setupapp "simora/internal/business/application/setup"
	"simora/internal/business/entity"
	grpcpkg "simora/pkg/grpc"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	workspacev1.UnimplementedBusinessWorkspaceServiceServer
	useCase      *setupapp.Service
	bootstrapper TenantBootstrapper
}

type TenantBootstrapper interface {
	Bootstrap(context.Context, businessapp.CreateRequest) (*entity.Business, error)
}

func New(useCase *setupapp.Service, bootstrapper TenantBootstrapper) *Handler {
	return &Handler{useCase: useCase, bootstrapper: bootstrapper}
}

func (h *Handler) GetBusinessProfile(ctx context.Context, _ *emptypb.Empty) (*workspacev1.BusinessProfileResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	profile, err := h.useCase.GetProfile(ctx, setupapp.GetProfileRequest{TenantID: tenantID})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return response(profile), nil
}

func (h *Handler) EnsureBusinessProfile(ctx context.Context, req *workspacev1.EnsureBusinessProfileRequest) (*workspacev1.BusinessProfileResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	profile, err := h.bootstrapper.Bootstrap(ctx, businessapp.CreateRequest{
		TenantID: tenantID, Name: req.GetName(), BusinessType: tenantBusinessType(req.GetBusinessType()),
		Currency: req.GetCurrency(), Timezone: req.GetTimezone(),
	})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return response(profile), nil
}

func (h *Handler) CompleteBusinessSetup(ctx context.Context, req *workspacev1.CompleteBusinessSetupRequest) (*workspacev1.BusinessProfileResponse, error) {
	tenantID, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	profile, err := h.useCase.Complete(ctx, setupapp.CompleteRequest{
		TenantID: tenantID, Name: req.GetName(), Kind: kindFromProto(req.GetKind()),
		Country: req.GetCountry(), Currency: req.GetCurrency(), Timezone: req.GetTimezone(),
	})
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}
	return response(profile), nil
}

func tenantID(ctx context.Context) (uint64, error) {
	id, err := grpcpkg.TenantIDFromContext(ctx)
	if err != nil || id == 0 {
		return 0, grpcpkg.Unauthenticated("authentication required")
	}
	return id, nil
}

func response(business *entity.Business) *workspacev1.BusinessProfileResponse {
	return &workspacev1.BusinessProfileResponse{Business: &workspacev1.BusinessProfile{
		Id: business.ID, Name: business.Name, Kind: kindToProto(business.Kind()),
		Country: business.Country, Currency: business.Currency, Timezone: business.Timezone,
		SetupCompleted: business.SetupCompleted,
		CreatedAt:      timestamppb.New(business.CreatedAt), UpdatedAt: timestamppb.New(business.UpdatedAt),
	}}
}

func kindFromProto(kind workspacev1.BusinessKind) entity.BusinessKind {
	switch kind {
	case workspacev1.BusinessKind_BUSINESS_KIND_RESTAURANT:
		return entity.BusinessKindRestaurant
	case workspacev1.BusinessKind_BUSINESS_KIND_CAFE:
		return entity.BusinessKindCafe
	case workspacev1.BusinessKind_BUSINESS_KIND_RETAIL:
		return entity.BusinessKindRetail
	case workspacev1.BusinessKind_BUSINESS_KIND_MANUFACTURING:
		return entity.BusinessKindManufacturing
	case workspacev1.BusinessKind_BUSINESS_KIND_OTHER:
		return entity.BusinessKindOther
	default:
		return ""
	}
}

func kindToProto(kind entity.BusinessKind) workspacev1.BusinessKind {
	switch kind {
	case entity.BusinessKindRestaurant:
		return workspacev1.BusinessKind_BUSINESS_KIND_RESTAURANT
	case entity.BusinessKindCafe:
		return workspacev1.BusinessKind_BUSINESS_KIND_CAFE
	case entity.BusinessKindRetail:
		return workspacev1.BusinessKind_BUSINESS_KIND_RETAIL
	case entity.BusinessKindManufacturing:
		return workspacev1.BusinessKind_BUSINESS_KIND_MANUFACTURING
	default:
		return workspacev1.BusinessKind_BUSINESS_KIND_OTHER
	}
}

func tenantBusinessType(value string) entity.BusinessType {
	switch value {
	case "retail":
		return entity.BusinessTypeRetail
	case "food_and_beverage":
		return entity.BusinessTypeFoodAndBeverage
	case "education":
		return entity.BusinessTypeEducation
	case "healthcare":
		return entity.BusinessTypeHealthcare
	case "other":
		return entity.BusinessTypeOther
	default:
		return entity.BusinessType(value)
	}
}
