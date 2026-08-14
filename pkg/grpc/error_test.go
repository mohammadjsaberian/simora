package grpc

import (
	"errors"
	"testing"

	"simora/pkg/richerror"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFromErrorDoesNotExposeUnexpectedErrors(t *testing.T) {
	err := FromError(errors.New("database password leaked"))
	require.Equal(t, codes.Internal, status.Code(err))
	require.Equal(t, "internal server error", status.Convert(err).Message())
}

func TestFromErrorMapsConflictToAlreadyExists(t *testing.T) {
	err := FromError(richerror.New("test").WithKind(richerror.KindConflict).WithMessage("email already exists"))
	require.Equal(t, codes.AlreadyExists, status.Code(err))
}
