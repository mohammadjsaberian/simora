package grpc

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Error(code codes.Code, message string) error {
	return status.Error(code, message)
}

func InvalidArgument(message string) error {
	return Error(codes.InvalidArgument, message)
}

func NotFound(message string) error {
	return Error(codes.NotFound, message)
}

func AlreadyExists(message string) error {
	return Error(codes.AlreadyExists, message)
}

func PermissionDenied(message string) error {
	return Error(codes.PermissionDenied, message)
}

func Unauthenticated(message string) error {
	return Error(codes.Unauthenticated, message)
}

func Internal(message string) error {
	return Error(codes.Internal, message)
}

func FailedPrecondition(message string) error {
	return Error(codes.FailedPrecondition, message)
}

func Unavailable(message string) error {
	return Error(codes.Unavailable, message)
}
