package redis

import (
	"context"
	"fmt"
	"strings"

	goredis "github.com/redis/go-redis/v9"

	rds "github.com/KhaledMo94/go-chat/internal/config/redis"
)

// SubscribeToServerChannel subscribes this server to its dedicated Redis channel.
func SubscribeToServerChannel(ctx context.Context, client *rds.Client, serverID string) (*goredis.PubSub, error) {
	serverID = strings.TrimSpace(serverID)
	if serverID == "" {
		return nil, fmt.Errorf("subscribe to server channel: server id is required")
	}

	channel := ServerPubSubChannel(serverID)
	pubsub := client.Subscribe(ctx, channel)
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, fmt.Errorf("subscribe to Redis channel %q: %w", channel, err)
	}
	return pubsub, nil
}

// ServerMessagePublisher publishes encoded deliveries to Redis server channels.
type ServerMessagePublisher struct {
	client *rds.Client
}

// NewServerMessagePublisher returns a Redis-backed server-channel publisher.
func NewServerMessagePublisher(client *rds.Client) *ServerMessagePublisher {
	return &ServerMessagePublisher{client: client}
}

// Publish sends a delivery to channel.
func (p *ServerMessagePublisher) Publish(ctx context.Context, channel string, payload []byte) error {
	channel = strings.TrimSpace(channel)
	if channel == "" {
		return fmt.Errorf("publish to server channel: channel is required")
	}
	if err := p.client.Publish(ctx, channel, payload).Err(); err != nil {
		return fmt.Errorf("publish to server channel %q: %w", channel, err)
	}
	return nil
}
