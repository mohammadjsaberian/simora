package grpc

import (
	"context"
	"testing"
	"time"

	"simora/pkg/auth"

	"github.com/stretchr/testify/require"
	grpcgo "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuthInterceptorEstablishesIdentityFromAccessToken(t *testing.T) {
	authService := auth.New("test-secret", time.Hour, time.Hour)
	token, err := authService.GenerateAccessToken(11, 22, 33)
	require.NoError(t, err)

	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs(
			"authorization",
			"Bearer "+token,
			"x-service-api-key",
			"panel-service-key",
		),
	)

	interceptor := AuthInterceptor(authService, map[string]string{
		"telegram": "telegram-service-key",
		"panel":    "panel-service-key",
	})

	_, err = interceptor(ctx, nil, &grpcgo.UnaryServerInfo{FullMethod: "/user.v1.getme.GetMeService/GetMe"}, func(ctx context.Context, _ any) (any, error) {
		userID, err := UserIDFromContext(ctx)
		require.NoError(t, err)
		require.Equal(t, uint64(11), userID)

		tenantID, err := TenantIDFromContext(ctx)
		require.NoError(t, err)
		require.Equal(t, uint64(22), tenantID)

		roleID, err := RoleIDFromContext(ctx)
		require.NoError(t, err)
		require.Equal(t, uint64(33), roleID)

		return nil, nil
	})
	require.NoError(t, err)
}

func TestAuthInterceptorRejectsRefreshAndZeroIdentityClaims(t *testing.T) {
	authService := auth.New("test-secret", time.Hour, time.Hour)
	refreshToken, err := authService.GenerateRefreshToken(1, 2, 3)
	require.NoError(t, err)
	zeroUserIDToken, err := authService.GenerateAccessToken(0, 2, 3)
	require.NoError(t, err)

	for _, token := range []string{
		refreshToken,
		zeroUserIDToken,
	} {
		ctx := metadata.NewIncomingContext(
			context.Background(),
			metadata.Pairs(
				"authorization",
				"Bearer "+token,
				"x-service-api-key",
				"panel-service-key",
			),
		)

		_, err := AuthInterceptor(authService, map[string]string{
			"telegram": "telegram-service-key",
			"panel":    "panel-service-key",
		})(ctx, nil, &grpcgo.UnaryServerInfo{FullMethod: "/user.v1.getme.GetMeService/GetMe"}, func(context.Context, any) (any, error) {
			return nil, nil
		})
		require.Equal(t, codes.Unauthenticated, status.Code(err))
	}
}

func TestAuthInterceptorRejectsMissingServiceKey(t *testing.T) {
	authService := auth.New("test-secret", time.Hour, time.Hour)
	token, err := authService.GenerateAccessToken(11, 22, 33)
	require.NoError(t, err)

	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("authorization", "Bearer "+token),
	)

	_, err = AuthInterceptor(authService, map[string]string{
		"telegram": "telegram-service-key",
		"panel":    "panel-service-key",
	})(ctx, nil, &grpcgo.UnaryServerInfo{FullMethod: "/user.v1.getme.GetMeService/GetMe"}, func(context.Context, any) (any, error) {
		return nil, nil
	})

	require.Equal(t, codes.Unauthenticated, status.Code(err))
}

func TestAuthInterceptorAllowsTrustedSnapshotServiceBoundaryWithoutUserJWT(t *testing.T) {
	authService := auth.New("test-secret", time.Hour, time.Hour)
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-service-api-key", "simulation-service-key"))
	called := false
	_, err := AuthInterceptor(authService, map[string]string{"simulation": "simulation-service-key"})(
		ctx, nil, &grpcgo.UnaryServerInfo{FullMethod: "/business.v1.state.BusinessStateService/GetBusinessSnapshotForTenant"},
		func(context.Context, any) (any, error) { called = true; return nil, nil },
	)
	require.NoError(t, err)
	require.True(t, called)
}

func TestAuthInterceptorRestrictsBusinessReconciliationToPanelAndRequiresUserJWT(t *testing.T) {
	authService := auth.New("test-secret", time.Hour, time.Hour)
	token, err := authService.GenerateAccessToken(11, 22, 33)
	require.NoError(t, err)
	method := "/business.v1.workspace.BusinessWorkspaceService/EnsureBusinessProfile"
	keys := map[string]string{"panel": "panel-service-key", "telegram": "telegram-service-key"}

	telegramCtx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"authorization", "Bearer "+token,
		"x-service-api-key", "telegram-service-key",
	))
	_, err = AuthInterceptor(authService, keys)(telegramCtx, nil, &grpcgo.UnaryServerInfo{FullMethod: method}, func(context.Context, any) (any, error) {
		return nil, nil
	})
	require.Equal(t, codes.PermissionDenied, status.Code(err))

	panelWithoutUser := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-service-api-key", "panel-service-key"))
	_, err = AuthInterceptor(authService, keys)(panelWithoutUser, nil, &grpcgo.UnaryServerInfo{FullMethod: method}, func(context.Context, any) (any, error) {
		return nil, nil
	})
	require.Equal(t, codes.Unauthenticated, status.Code(err))

	panelCtx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"authorization", "Bearer "+token,
		"x-service-api-key", "panel-service-key",
	))
	called := false
	_, err = AuthInterceptor(authService, keys)(panelCtx, nil, &grpcgo.UnaryServerInfo{FullMethod: method}, func(ctx context.Context, _ any) (any, error) {
		called = true
		tenantID, tenantErr := TenantIDFromContext(ctx)
		require.NoError(t, tenantErr)
		require.Equal(t, uint64(22), tenantID)
		return nil, nil
	})
	require.NoError(t, err)
	require.True(t, called)
}
