package repository

import "context"

// HeartbeatStore tracks whether a user is actively using the app until its TTL expires.
type HeartbeatStore interface {
	Store(ctx context.Context, userID int64) error
	Online(ctx context.Context, userID int64) (bool, error)
}
