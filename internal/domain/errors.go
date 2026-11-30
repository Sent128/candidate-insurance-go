package domain

import "fmt"

type ErrorKind string

const (
	ErrorKindValidation ErrorKind = "validation"
	ErrorKindNotFound   ErrorKind = "not_found"
	ErrorKindConflict   ErrorKind = "conflict"
	ErrorKindInternal   ErrorKind = "internal"
)

type AppError struct {
	Kind    ErrorKind
	Message string
	Errors  map[string][]string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

func Validation(message string, errs map[string][]string) *AppError {
	return &AppError{Kind: ErrorKindValidation, Message: message, Errors: errs}
}

func NotFound(message string) *AppError {
	return &AppError{Kind: ErrorKindNotFound, Message: message}
}

func Conflict(message string, errs map[string][]string) *AppError {
	return &AppError{Kind: ErrorKindConflict, Message: message, Errors: errs}
}

func Internal(message string, err error) *AppError {
	return &AppError{Kind: ErrorKindInternal, Message: message, Err: err}
}
