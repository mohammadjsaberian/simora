package middleware

import (
	usergrpc "simora/internal/panel/delivery/grpc/client/user"
	"simora/pkg/auth"
	grpcpkg "simora/pkg/grpc"

	"github.com/labstack/echo/v4"
)

// AuthContext forwards credentials to the User service and, when credentials
// are present, establishes the same canonical identity in the HTTP context.
// Public routes remain reachable without an Authorization header; the User
// service remains the authoritative boundary for protected gRPC methods.
func AuthContext(authService *auth.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			ctx := usergrpc.AttachAuthorization(
				c.Request().Context(),
				header,
			)

			if header != "" {
				claims, err := authService.VerifyAccessBearerToken(header)
				if err == nil {
					ctx = grpcpkg.WithTenantID(ctx, claims.TenantID)
					ctx = grpcpkg.WithUserID(ctx, claims.UserID)
					ctx = grpcpkg.WithRoleID(ctx, claims.RoleID)
				}
			}

			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}
