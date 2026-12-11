package domain

import "errors"

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrAlreadyRegistered = errors.New("user already registered")
)

type User struct {
	Username string
	Email    string
}
