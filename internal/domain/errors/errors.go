package errors

import "errors"

var (
	ErrDatabase            = errors.New("database error")
	ErrNotFound            = errors.New("resource not found")
	ErrInvalidInput        = errors.New("invalid input")
	ErrForbidden           = errors.New("forbidden")
	ErrWorkerHasReferences = errors.New("worker has shifts or operations")
)
