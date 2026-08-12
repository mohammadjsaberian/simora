package server

import (
	"context"
	"errors"

	"simora/pkg/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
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
		return 0, errors.New("user id missing")
	}

	id, ok := value.(uint64)

	if !ok {
		return 0, errors.New("invalid user id")
	}

	return id, nil
}

func RoleIDFromContext(
	ctx context.Context,
) (uint64, error) {

	value := ctx.Value(roleIDKey)

	if value == nil {
		return 0, errors.New("role id missing")
	}

	id, ok := value.(uint64)

	if !ok {
		return 0, errors.New("invalid role id")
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
func AuthInterceptor(
	authService *auth.Service,
) grpc.UnaryServerInterceptor {

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		switch info.FullMethod {

		case "/user.v1.register.RegisterService/Register",
			"/user.v1.login.LoginService/Login",
			"/user.v1.refresh.RefreshService/Refresh":

			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)

		if !ok {
			return nil, status.Error(
				codes.Unauthenticated,
				"missing metadata",
			)
		}

		values := md.Get("authorization")

		if len(values) == 0 {
			return nil, status.Error(
				codes.Unauthenticated,
				"missing authorization",
			)
		}

		token, err := auth.ExtractBearerToken(values[0])
		if err != nil {
			return nil, status.Error(
				codes.Unauthenticated,
				err.Error(),
			)
		}

		claims, err := authService.Parse(token)

		if err != nil {
			return nil, status.Error(
				codes.Unauthenticated,
				err.Error(),
			)
		}

		ctx = WithTenantID(
			ctx,
			claims.TenantID,
		)

		ctx = WithUserID(
			ctx,
			claims.UserID,
		)

		ctx = WithRoleID(
			ctx,
			claims.RoleID,
		)

		return handler(
			ctx,
			req,
		)
	}
}
