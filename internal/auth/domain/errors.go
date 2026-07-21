package domain

import "errors"

var (
	ErrSessionNotFound  = errors.New("session not found")
	ErrClientNotAllowed = errors.New("client not allowed")
)
