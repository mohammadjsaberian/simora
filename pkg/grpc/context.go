package grpc

import (
	"context"
	"errors"

	"simora/pkg/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type contextKey string

const (
	tenantIDKey contextKey = "tenant_id"
	userIDKey   contextKey = "user_id"
	roleIDKey   contextKey = "role_id"
)

func TenantIDFromContext(
	ctx context.Context,
) (uint64, error) {

	value := ctx.Value(tenantIDKey)

	if value == nil {
		return 0, errors.New("tenant id missing")
	}

	id, ok := value.(uint64)
	if !ok {
		return 0, errors.New("invalid tenant id")
	}

	return id, nil
}

func UserIDFromContext(
	ctx context.Context,
) (uint64, error) {

	value := ctx.Value(userIDKey)

	if value == nil {
		return 0, errors.New("user id missing grpc")
	}

	id, ok := value.(uint64)
	if !ok {
		return 0, errors.New("invalid user id grpc")
	}

	return id, nil
}

func RoleIDFromContext(
	ctx context.Context,
) (uint64, error) {

	value := ctx.Value(roleIDKey)

	if value == nil {
		return 0, errors.New("role id missing grpc")
	}

	id, ok := value.(uint64)
	if !ok {
		return 0, errors.New("invalid role id grpc")
	}

	return id, nil
}

func WithTenantID(
	ctx context.Context,
	id uint64,
) context.Context {
	return context.WithValue(
		ctx,
		tenantIDKey,
		id,
	)
}

func WithUserID(
	ctx context.Context,
	id uint64,
) context.Context {
	return context.WithValue(
		ctx,
		userIDKey,
		id,
	)
}

func WithRoleID(
	ctx context.Context,
	id uint64,
) context.Context {
	return context.WithValue(
		ctx,
		roleIDKey,
		id,
	)
}

// AuthInterceptor enforces service authentication first, then user JWT auth
// for user-scoped RPCs.
func AuthInterceptor(
	authService *auth.Service,
	serviceAPIKeys map[string]string,
) grpc.UnaryServerInterceptor {

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		// Service-to-service authentication lives at the transport boundary.
		if err := VerifyServiceAPIKey(ctx, serviceAPIKeys); err != nil {
			return nil, Unauthenticated("service authentication required grpc")
		}
		if info.FullMethod == "/business.v1.state.BusinessStateService/GetBusinessSnapshotForTenant" {
			if err := VerifyServiceAPIKeyFor(ctx, serviceAPIKeys, "simulation"); err != nil {
				return nil, PermissionDenied("simulation service authentication required")
			}
			return handler(ctx, req)
		}
		if info.FullMethod == "/business.v1.workspace.BusinessWorkspaceService/EnsureBusinessProfile" {
			if err := VerifyServiceAPIKeyFor(ctx, serviceAPIKeys, "panel"); err != nil {
				return nil, PermissionDenied("panel service authentication required")
			}
		}

		switch info.FullMethod {

		case "/user.v1.register.RegisterService/Register",
			"/user.v1.login.LoginService/Login",
			"/user.v1.refresh.RefreshService/Refresh",
			"/telegram.v1.user.TelegramIdentityService/ResolveIdentity",
			"/telegram.v1.user.TelegramIdentityService/CreateIdentity",
			"/telegram.v1.user.TelegramGetMeService/GetMe":

			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, Unauthenticated("authentication required")
		}

		values := md.Get("authorization")

		if len(values) == 0 {
			return nil, Unauthenticated("authentication required")
		}

		// User authentication remains a separate concern from service trust.
		claims, err := authService.VerifyAccessBearerToken(values[0])
		if err != nil {
			return nil, Unauthenticated("authInterceptor required in grpc")
		}

		ctx = WithTenantID(ctx, claims.TenantID)
		ctx = WithUserID(ctx, claims.UserID)
		ctx = WithRoleID(ctx, claims.RoleID)

		return handler(ctx, req)
	}
}
