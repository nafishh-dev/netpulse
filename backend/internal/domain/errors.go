package domain

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
	ErrInvalidInput       = errors.New("invalid input")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrScanInProgress     = errors.New("monitor scan already in progress")
	ErrUnavailable        = errors.New("service unavailable")
	ErrTimeout            = errors.New("request timed out")
)
