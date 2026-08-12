package server

import (
	"errors"

	"simora/pkg/richerror"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) grpcError(err error) error {

	if err == nil {
		return nil
	}

	var re richerror.Error

	if !errors.As(err, &re) {
		return status.Error(
			codes.Internal,
			err.Error(),
		)
	}

	return status.Error(
		mapCode(re.Kind()),
		re.Message(),
	)
}

func mapCode(kind richerror.Kind) codes.Code {

	switch kind {

	case richerror.KindInvalid:
		return codes.InvalidArgument

	case richerror.KindNotFound:
		return codes.NotFound

	case richerror.KindAlreadyExists:
		return codes.AlreadyExists

	case richerror.KindUnauthorized:
		return codes.Unauthenticated

	case richerror.KindForbidden:
		return codes.PermissionDenied

	case richerror.KindUnexpected:
		return codes.Internal

	default:
		return codes.Internal
	}
}
