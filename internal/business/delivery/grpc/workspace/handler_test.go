package workspace

import (
	"context"
	"testing"

	workspacev1 "simora/contract/proto/business/v1/workspace"
	businessapp "simora/internal/business/application/business"
	"simora/internal/business/entity"
	grpcpkg "simora/pkg/grpc"

	"github.com/stretchr/testify/require"
)

type bootstrapperFake struct {
	request businessapp.CreateRequest
}

func (f *bootstrapperFake) Bootstrap(_ context.Context, request businessapp.CreateRequest) (*entity.Business, error) {
	f.request = request
	return &entity.Business{ID: 7, TenantID: request.TenantID, Name: request.Name, BusinessType: request.BusinessType,
		Currency: request.Currency, Timezone: request.Timezone, Granularity: entity.OfferingGranularityCategory}, nil
}

func TestEnsureBusinessProfileUsesAuthenticatedTenant(t *testing.T) {
	bootstrapper := &bootstrapperFake{}
	handler := New(nil, bootstrapper)
	ctx := grpcpkg.WithTenantID(context.Background(), 42)

	response, err := handler.EnsureBusinessProfile(ctx, &workspacev1.EnsureBusinessProfileRequest{
		Name: "Recovered Business", BusinessType: "retail", Currency: "IRR", Timezone: "Asia/Tehran",
	})

	require.NoError(t, err)
	require.Equal(t, uint64(42), bootstrapper.request.TenantID)
	require.Equal(t, entity.BusinessTypeRetail, bootstrapper.request.BusinessType)
	require.Equal(t, uint64(7), response.GetBusiness().GetId())
	require.False(t, response.GetBusiness().GetSetupCompleted())
}
