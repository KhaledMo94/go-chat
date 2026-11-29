package repository

import "context"

// HeartbeatStore keeps a user heartbeat in Redis until its TTL expires.
type HeartbeatStore interface {
	Store(ctx context.Context, userID int64) error
	Get(ctx context.Context, userID int64) (string, error)
	Online(ctx context.Context, userID int64) (bool, error)
}
