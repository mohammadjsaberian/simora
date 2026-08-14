package grpc

import (
	"errors"
	"net/http"

	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

type HTTPError struct {
	Status  int
	Message string
}

func Map(err error) HTTPError {

	if err == nil {
		return HTTPError{
			Status: http.StatusOK,
		}
	}

	st, ok := grpcstatus.FromError(err)
	if !ok {

		return HTTPError{
			Status:  http.StatusInternalServerError,
			Message: "internal server error",
		}
	}

	return HTTPError{
		Status:  toHTTPStatus(st.Code()),
		Message: st.Message(),
	}
}

func toHTTPStatus(code codes.Code) int {

	switch code {

	case codes.InvalidArgument:
		return http.StatusBadRequest

	case codes.NotFound:
		return http.StatusNotFound

	case codes.AlreadyExists:
		return http.StatusConflict

	case codes.PermissionDenied:
		return http.StatusForbidden

	case codes.Unauthenticated:
		return http.StatusUnauthorized

	case codes.FailedPrecondition:
		return http.StatusPreconditionFailed

	case codes.Unavailable:
		return http.StatusServiceUnavailable

	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout

	default:
		return http.StatusInternalServerError
	}
}

func IsGRPC(err error) bool {
	_, ok := grpcstatus.FromError(err)
	return ok
}

func IsCode(err error, code codes.Code) bool {

	st, ok := grpcstatus.FromError(err)
	if !ok {
		return false
	}

	return st.Code() == code
}

func Is(err error, target error) bool {
	return errors.Is(err, target)
}
