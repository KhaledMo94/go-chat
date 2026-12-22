package redis

import (
	"context"
	"fmt"
	"time"

	rds "github.com/KhaledMo94/go-chat/internal/config/redis"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// HeartbeatRepository stores app-presence heartbeats with a TTL.
type HeartbeatRepository struct {
	client *rds.Client
}

const appPresenceTTL = 5 * time.Minute

// NewHeartbeatRepository returns an app-presence repository with a five-minute TTL.
func NewHeartbeatRepository(client *rds.Client) *HeartbeatRepository {
	return &HeartbeatRepository{client: client}
}

var _ repository.HeartbeatStore = (*HeartbeatRepository)(nil)

// Store marks the user's app as open until the presence key expires.
func (r *HeartbeatRepository) Store(ctx context.Context, userID int64) error {
	key := UserAppPresenceKey(userID)
	if err := r.client.Set(ctx, key, "open", appPresenceTTL).Err(); err != nil {
		return fmt.Errorf("store heartbeat %d: %w", userID, err)
	}
	return nil
}

// Online reports whether the user's app-presence key is still present.
func (r *HeartbeatRepository) Online(ctx context.Context, userID int64) (bool, error) {
	count, err := r.client.Exists(ctx, UserAppPresenceKey(userID)).Result()
	if err != nil {
		return false, fmt.Errorf("heartbeat online %d: %w", userID, err)
	}
	return count > 0, nil
}
