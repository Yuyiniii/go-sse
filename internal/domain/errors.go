package domain

import "errors"

var (
	ErrClientNotFound     = errors.New("client not found")
	ErrTooManyConnections = errors.New("too many connections for this user")
)
