package redis

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"

	rds "github.com/KhaledMo94/go-chat/internal/config/redis"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// HeartbeatRepository stores user heartbeats with a TTL.
type HeartbeatRepository struct {
	client *rds.Client
	ttl    time.Duration
}

// NewHeartbeatRepository returns a heartbeat repository.
// ttlSeconds is how long each stored key remains, loaded from HEARTBEAT_SECONDS.
func NewHeartbeatRepository(client *rds.Client, ttlSeconds int) *HeartbeatRepository {
	return &HeartbeatRepository{
		client: client,
		ttl:    time.Duration(ttlSeconds) * time.Second,
	}
}

var _ repository.HeartbeatStore = (*HeartbeatRepository)(nil)

// Store writes the user id at the heartbeat key and sets the TTL.
func (r *HeartbeatRepository) Store(ctx context.Context, userID int64) error {
	key := UserHeartbeatKey(userID)
	if err := r.client.Set(ctx, key, strconv.FormatInt(userID, 10), r.ttl).Err(); err != nil {
		return fmt.Errorf("store heartbeat %d: %w", userID, err)
	}
	return nil
}

// Get reads the value stored for a user's heartbeat key.
func (r *HeartbeatRepository) Get(ctx context.Context, userID int64) (string, error) {
	value, err := r.client.Get(ctx, UserHeartbeatKey(userID)).Result()
	if err != nil {
		return "", fmt.Errorf("get heartbeat %d: %w", userID, err)
	}
	return value, nil
}

// Online reports whether the user's heartbeat key is still present.
func (r *HeartbeatRepository) Online(ctx context.Context, userID int64) (bool, error) {
	err := r.client.Get(ctx, UserHeartbeatKey(userID)).Err()
	if errors.Is(err, goredis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("heartbeat online %d: %w", userID, err)
	}
	return true, nil
}
