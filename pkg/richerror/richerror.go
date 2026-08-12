package richerror

import "errors"

type Error struct {
	kind Kind

	op Op

	message string

	err error

	meta map[string]any
}

func New(op Op) Error {
	return Error{
		op: op,
	}
}

func (e Error) Error() string {
	return e.Message()
}

func (e Error) Unwrap() error {
	return e.err
}

func (e Error) WithKind(kind Kind) Error {
	e.kind = kind
	return e
}

func (e Error) WithMessage(message string) Error {
	e.message = message
	return e
}

func (e Error) WithErr(err error) Error {
	e.err = err
	return e
}

func (e Error) WithOp(op Op) Error {
	e.op = op
	return e
}

func (e Error) WithMeta(meta map[string]any) Error {
	e.meta = meta
	return e
}

func (e Error) Kind() Kind {

	if e.kind != 0 {
		return e.kind
	}

	var re Error

	if errors.As(e.err, &re) {
		return re.Kind()
	}

	return 0
}

func (e Error) Message() string {

	if e.message != "" {
		return e.message
	}

	var re Error

	if errors.As(e.err, &re) {
		return re.Message()
	}

	if e.err != nil {
		return e.err.Error()
	}

	return ""
}

func (e Error) Op() Op {

	if e.op != "" {
		return e.op
	}

	var re Error

	if errors.As(e.err, &re) {
		return re.Op()
	}

	return ""
}

func (e Error) Meta() map[string]any {

	if e.meta != nil {
		return e.meta
	}

	var re Error

	if errors.As(e.err, &re) {
		return re.Meta()
	}

	return nil
}
