package business

import (
	"context"
	"testing"

	"simora/internal/panel/param"
	grpcpkg "simora/pkg/grpc"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type profileBusinessFake struct {
	profile   param.BusinessProfile
	getErr    error
	bootstrap *param.BusinessBootstrap
}

func (f *profileBusinessFake) GetBusinessProfile(context.Context) (param.BusinessProfile, error) {
	return f.profile, f.getErr
}

func (f *profileBusinessFake) EnsureBusinessProfile(_ context.Context, value param.BusinessBootstrap) (param.BusinessProfile, error) {
	f.bootstrap = &value
	return param.BusinessProfile{ID: 71, Name: value.Name, Currency: value.Currency, Timezone: value.Timezone}, nil
}

type profileUserFake struct {
	identity param.GetMeResponse
	err      error
}

func (f profileUserFake) GetMe(context.Context) (param.GetMeResponse, error) {
	return f.identity, f.err
}

func TestProfileResolverReconcilesMissingBusinessForAuthenticatedExistingTenant(t *testing.T) {
	businesses := &profileBusinessFake{getErr: status.Error(codes.NotFound, "business not found")}
	users := profileUserFake{identity: param.GetMeResponse{
		ID: 9, Tenant: param.Tenant{ID: 42, Name: "Existing Tenant", BusinessType: "retail"},
		BusinessCurrency: "IRR", BusinessTimezone: "Asia/Tehran",
	}}
	ctx := grpcpkg.WithTenantID(context.Background(), 42)

	profile, err := NewProfileResolver(businesses, users).Resolve(ctx)

	require.NoError(t, err)
	require.Equal(t, uint64(71), profile.ID)
	require.False(t, profile.SetupCompleted)
	require.Equal(t, &param.BusinessBootstrap{
		Name: "Existing Tenant", BusinessType: "retail", Currency: "IRR", Timezone: "Asia/Tehran",
	}, businesses.bootstrap)
}

func TestProfileResolverDoesNotCreateBusinessForOrphanedJWT(t *testing.T) {
	businesses := &profileBusinessFake{getErr: status.Error(codes.NotFound, "business not found")}
	users := profileUserFake{err: status.Error(codes.NotFound, "user not found")}

	_, err := NewProfileResolver(businesses, users).Resolve(grpcpkg.WithTenantID(context.Background(), 42))

	require.Equal(t, codes.Unauthenticated, status.Code(err))
	require.Nil(t, businesses.bootstrap)
}

func TestProfileResolverRejectsTenantIdentityMismatch(t *testing.T) {
	businesses := &profileBusinessFake{getErr: status.Error(codes.NotFound, "business not found")}
	users := profileUserFake{identity: param.GetMeResponse{Tenant: param.Tenant{ID: 99}}}

	_, err := NewProfileResolver(businesses, users).Resolve(grpcpkg.WithTenantID(context.Background(), 42))

	require.Equal(t, codes.PermissionDenied, status.Code(err))
	require.Nil(t, businesses.bootstrap)
}
