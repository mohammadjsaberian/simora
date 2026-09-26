package business

import (
	"context"
	"time"

	workspacev1 "simora/contract/proto/business/v1/workspace"
	"simora/internal/panel/param"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (c *Client) GetBusinessProfile(ctx context.Context) (param.BusinessProfile, error) {
	resp, err := c.workspaceClient.GetBusinessProfile(ctx, &emptypb.Empty{})
	if err != nil {
		return param.BusinessProfile{}, err
	}
	return businessFromProto(resp.GetBusiness()), nil
}

func (c *Client) EnsureBusinessProfile(ctx context.Context, bootstrap param.BusinessBootstrap) (param.BusinessProfile, error) {
	resp, err := c.workspaceClient.EnsureBusinessProfile(ctx, &workspacev1.EnsureBusinessProfileRequest{
		Name: bootstrap.Name, BusinessType: bootstrap.BusinessType,
		Currency: bootstrap.Currency, Timezone: bootstrap.Timezone,
	})
	if err != nil {
		return param.BusinessProfile{}, err
	}
	return businessFromProto(resp.GetBusiness()), nil
}

func (c *Client) CompleteBusinessSetup(ctx context.Context, req param.CompleteBusinessSetupRequest) (param.BusinessProfile, error) {
	resp, err := c.workspaceClient.CompleteBusinessSetup(ctx, &workspacev1.CompleteBusinessSetupRequest{
		Name: req.Name, Kind: kindToProto(req.Kind), Country: req.Country,
		Currency: req.Currency, Timezone: req.Timezone,
	})
	if err != nil {
		return param.BusinessProfile{}, err
	}
	return businessFromProto(resp.GetBusiness()), nil
}

func businessFromProto(business *workspacev1.BusinessProfile) param.BusinessProfile {
	if business == nil {
		return param.BusinessProfile{}
	}
	var createdAt, updatedAt time.Time
	if business.GetCreatedAt() != nil {
		createdAt = business.GetCreatedAt().AsTime()
	}
	if business.GetUpdatedAt() != nil {
		updatedAt = business.GetUpdatedAt().AsTime()
	}
	return param.BusinessProfile{
		ID: business.GetId(), Name: business.GetName(), Kind: kindFromProto(business.GetKind()),
		Country: business.Country, Currency: business.GetCurrency(), Timezone: business.GetTimezone(),
		SetupCompleted: business.GetSetupCompleted(), CreatedAt: createdAt, UpdatedAt: updatedAt,
	}
}

func kindToProto(kind string) workspacev1.BusinessKind {
	switch kind {
	case "RESTAURANT":
		return workspacev1.BusinessKind_BUSINESS_KIND_RESTAURANT
	case "CAFE":
		return workspacev1.BusinessKind_BUSINESS_KIND_CAFE
	case "RETAIL":
		return workspacev1.BusinessKind_BUSINESS_KIND_RETAIL
	case "MANUFACTURING":
		return workspacev1.BusinessKind_BUSINESS_KIND_MANUFACTURING
	case "OTHER":
		return workspacev1.BusinessKind_BUSINESS_KIND_OTHER
	default:
		return workspacev1.BusinessKind_BUSINESS_KIND_UNSPECIFIED
	}
}

func kindFromProto(kind workspacev1.BusinessKind) string {
	switch kind {
	case workspacev1.BusinessKind_BUSINESS_KIND_RESTAURANT:
		return "RESTAURANT"
	case workspacev1.BusinessKind_BUSINESS_KIND_CAFE:
		return "CAFE"
	case workspacev1.BusinessKind_BUSINESS_KIND_RETAIL:
		return "RETAIL"
	case workspacev1.BusinessKind_BUSINESS_KIND_MANUFACTURING:
		return "MANUFACTURING"
	default:
		return "OTHER"
	}
}
