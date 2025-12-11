package service

import "errors"

var (
    ErrMissingFields      = errors.New("missing required fields")
    ErrInvalidEmail       = errors.New("invalid email format")
    ErrWeakPassword       = errors.New("password too weak")
    ErrEmailAlreadyExists = errors.New("email already registered")
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrInternalServer     = errors.New("internal server error")
)