package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	rds "github.com/KhaledMo94/go-chat/internal/config/redis"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// ConnectionHeartbeatRepository stores the server owning a user's TCP connection.
type ConnectionHeartbeatRepository struct {
	client *rds.Client
}

const connectionHeartbeatTTL = 5 * time.Minute

// NewConnectionHeartbeatRepository returns a connection-heartbeat repository.
func NewConnectionHeartbeatRepository(client *rds.Client) *ConnectionHeartbeatRepository {
	return &ConnectionHeartbeatRepository{client: client}
}

var _ repository.ConnectionHeartbeatStore = (*ConnectionHeartbeatRepository)(nil)

// Store records the owning server and refreshes the connection heartbeat TTL.
func (r *ConnectionHeartbeatRepository) Store(ctx context.Context, userID int64, serverID string) error {
	if err := r.client.Set(ctx, UserConnectionServerKey(userID), serverID, connectionHeartbeatTTL).Err(); err != nil {
		return fmt.Errorf("store connection heartbeat for user %d: %w", userID, err)
	}
	return nil
}

// Get returns the owning server, or an empty string when the heartbeat has expired.
func (r *ConnectionHeartbeatRepository) Get(ctx context.Context, userID int64) (string, error) {
	serverID, err := r.client.Get(ctx, UserConnectionServerKey(userID)).Result()
	if errors.Is(err, goredis.Nil) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get connection heartbeat for user %d: %w", userID, err)
	}
	return serverID, nil
}

// GetServerChannel returns the Pub/Sub channel for the user's current server.
// It returns an empty channel when the connection heartbeat has expired.
func (r *ConnectionHeartbeatRepository) GetServerChannel(ctx context.Context, userID int64) (string, error) {
	serverID, err := r.Get(ctx, userID)
	if err != nil || serverID == "" {
		return "", err
	}
	return ServerPubSubChannel(serverID), nil
}
