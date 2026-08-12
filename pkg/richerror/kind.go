package richerror

type Kind uint8

const (
	KindInvalid Kind = iota + 1
	KindForbidden
	KindNotFound
	KindConflict
	KindUnauthorized
	KindUnexpected
	KindAlreadyExists
)

type Op string
