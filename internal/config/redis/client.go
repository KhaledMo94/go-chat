package redis

import (
	"context"
	"fmt"

	goredis "github.com/redis/go-redis/v9"

	"github.com/KhaledMo94/go-chat/internal/config"
)

// Client is the Redis connection. Methods added here sit alongside the
// promoted redis.Client methods.
type Client struct {
	*goredis.Client
}

var _ config.Pinger = (*Client)(nil)

// New opens a client using cfg and checks that Redis accepts connections.
func New(ctx context.Context, cfg Config) (*Client, error) {
	client := goredis.NewClient(&goredis.Options{
		Addr:         cfg.Addr(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})

	db := &Client{Client: client}
	if err := db.Health(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Ping reports whether Redis is accepting commands.
func (c *Client) Ping(ctx context.Context) config.Status {
	if err := c.Health(ctx); err != nil {
		return config.Status{Err: err}
	}
	return config.Status{Healthy: true}
}

// Health reports whether Redis accepts a command from the client.
func (c *Client) Health(ctx context.Context) error {
	if c == nil || c.Client == nil {
		return fmt.Errorf("redis client is not open")
	}
	if err := c.Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis health: %w", err)
	}
	return nil
}

// Close closes every connection in the client pool.
func (c *Client) Close() {
	if c == nil || c.Client == nil {
		return
	}
	_ = c.Client.Close()
}
