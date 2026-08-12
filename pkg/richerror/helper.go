package richerror

import "errors"

func IsKind(err error, kind Kind) bool {

	var re Error

	if !errors.As(err, &re) {
		return false
	}

	return re.Kind() == kind
}

func IsNotFound(err error) bool {
	return IsKind(err, KindNotFound)
}

func IsInvalid(err error) bool {
	return IsKind(err, KindInvalid)
}

func IsForbidden(err error) bool {
	return IsKind(err, KindForbidden)
}

func IsConflict(err error) bool {
	return IsKind(err, KindConflict)
}

func IsAlreadyExists(err error) bool {
	return IsKind(err, KindAlreadyExists)
}

func IsUnauthorized(err error) bool {
	return IsKind(err, KindUnauthorized)
}

func IsUnexpected(err error) bool {
	return IsKind(err, KindUnexpected)
}
