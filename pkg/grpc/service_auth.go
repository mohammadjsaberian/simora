package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/metadata"
)

const serviceAPIKeyMetadataKey = "x-service-api-key"

var errServiceAuthenticationRequired = errors.New("service authentication required")

func ServiceAPIKeyFromContext(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", errServiceAuthenticationRequired
	}

	values := md.Get(serviceAPIKeyMetadataKey)
	if len(values) == 0 || values[0] == "" {
		return "", errServiceAuthenticationRequired
	}

	return values[0], nil
}

func VerifyServiceAPIKey(
	ctx context.Context,
	expected map[string]string,
) error {
	actual, err := ServiceAPIKeyFromContext(ctx)
	if err != nil {
		return err
	}

	for _, expectedKey := range expected {
		if expectedKey != "" && actual == expectedKey {
			return nil
		}
	}

	return errServiceAuthenticationRequired
}

func VerifyServiceAPIKeyFor(ctx context.Context, expected map[string]string, serviceNames ...string) error {
	actual, err := ServiceAPIKeyFromContext(ctx)
	if err != nil {
		return err
	}
	for _, name := range serviceNames {
		if expected[name] != "" && actual == expected[name] {
			return nil
		}
	}
	return errServiceAuthenticationRequired
}
