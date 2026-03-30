package service

import "errors"

var (
	ErrNotFound          = errors.New("secret not found")
	ErrConflict          = errors.New("secret version conflict")
	ErrAlreadyExists     = errors.New("secret already exists")
	ErrSecretTooLarge    = errors.New("secret value too large")
	ErrInvalidArgument   = errors.New("invalid argument")
	ErrMarkedForDeletion = errors.New("secret is scheduled for deletion")
)
