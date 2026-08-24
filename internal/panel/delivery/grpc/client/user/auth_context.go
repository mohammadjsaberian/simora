package user

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type authorizationContextKey struct{}

func AttachAuthorization(
	ctx context.Context,
	header string,
) context.Context {
	if header == "" {
		return ctx
	}

	return context.WithValue(
		ctx,
		authorizationContextKey{},
		header,
	)
}

func AuthUnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req interface{},
		reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		header, ok := ctx.Value(authorizationContextKey{}).(string)
		if !ok || header == "" {
			return invoker(ctx, method, req, reply, cc, opts...)
		}

		md, _ := metadata.FromOutgoingContext(ctx)
		md = md.Copy()
		md.Set("authorization", header)

		ctx = metadata.NewOutgoingContext(ctx, md)

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// ServiceAuthUnaryClientInterceptor attaches the trusted service credential to
// every outbound gRPC request from the panel.
func ServiceAuthUnaryClientInterceptor(serviceAPIKey string) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req interface{},
		reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		if serviceAPIKey == "" {
			return invoker(ctx, method, req, reply, cc, opts...)
		}

		md, _ := metadata.FromOutgoingContext(ctx)
		md = md.Copy()
		md.Set("x-service-api-key", serviceAPIKey)

		ctx = metadata.NewOutgoingContext(ctx, md)

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
