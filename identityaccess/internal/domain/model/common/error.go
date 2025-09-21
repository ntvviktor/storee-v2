package common

import "errors"

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotEnabled     = errors.New("user account is not enabled")
	ErrInvalidEmail       = errors.New("invalid email format")
	ErrWeakPassword       = errors.New("password does not meet security requirements")
	ErrInvalidUsername    = errors.New("invalid username format")
)
