package repository

import "context"

// ConnectionHeartbeatStore tracks which server currently owns a user's TCP connection.
type ConnectionHeartbeatStore interface {
	Store(ctx context.Context, userID int64, serverID string) error
	Get(ctx context.Context, userID int64) (string, error)
	GetServerChannel(ctx context.Context, userID int64) (string, error)
}
