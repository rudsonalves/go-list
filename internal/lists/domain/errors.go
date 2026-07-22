package domain

import (
	"errors"
)

var (
	ErrListNotFound       = errors.New("list not found")
	ErrMembershipNotFound = errors.New("membership not found")
	ErrPermissionDenied   = errors.New("permission denied")
)
