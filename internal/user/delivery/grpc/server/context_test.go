package server

import (
	"context"
	"testing"
	"time"

	"simora/pkg/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuthInterceptorRejectsMalformedAuthorization(t *testing.T) {
	tests := []struct {
		name          string
		authorization string
	}{
		{name: "scheme without token", authorization: "Bearer"},
		{name: "wrong scheme", authorization: "Basic token"},
		{name: "extra token field", authorization: "Bearer token extra"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := metadata.NewIncomingContext(
				context.Background(),
				metadata.Pairs("authorization", tt.authorization),
			)

			handlerCalled := false
			_, err := AuthInterceptor(auth.New("test-secret", time.Hour, time.Hour))(
				ctx,
				nil,
				&grpc.UnaryServerInfo{
					FullMethod: "/user.v1.getme.GetMeService/GetMe",
				},
				func(context.Context, any) (any, error) {
					handlerCalled = true
					return nil, nil
				},
			)

			if status.Code(err) != codes.Unauthenticated {
				t.Fatalf("expected Unauthenticated, got %v", status.Code(err))
			}

			if handlerCalled {
				t.Fatal("handler must not be called for malformed authorization")
			}
		})
	}
}
