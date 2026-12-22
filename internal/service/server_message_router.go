package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KhaledMo94/go-chat/internal/pubsub"
)

// ServerChannelPublisher publishes an encoded delivery to a Redis server channel.
type ServerChannelPublisher interface {
	Publish(ctx context.Context, channel string, payload []byte) error
}

// ServerMessageRouter routes user deliveries to the instance owning their connection.
type ServerMessageRouter struct {
	connections   ConnectionHeartbeatService
	publisher     ServerChannelPublisher
	serverChannel string
}

// NewServerMessageRouter returns a router for this server instance.
func NewServerMessageRouter(
	connections ConnectionHeartbeatService,
	publisher ServerChannelPublisher,
	serverChannel string,
) *ServerMessageRouter {
	return &ServerMessageRouter{
		connections:   connections,
		publisher:     publisher,
		serverChannel: serverChannel,
	}
}

// RouteToUser publishes a delivery when the user is connected to another server.
// It returns false when the delivery should be handled by this server's local hub.
func (r *ServerMessageRouter) RouteToUser(ctx context.Context, userID int64, payload []byte) (bool, error) {
	if userID < 1 {
		return false, fmt.Errorf("route message: user id is required")
	}

	targetChannel, err := r.connections.GetServerChannel(ctx, userID)
	if err != nil {
		return false, err
	}
	if targetChannel == "" || targetChannel == r.serverChannel {
		return false, nil
	}

	message, err := json.Marshal(pubsub.UserDelivery{
		UserID:  userID,
		Payload: json.RawMessage(payload),
	})
	if err != nil {
		return false, fmt.Errorf("encode user delivery: %w", err)
	}
	if err := r.publisher.Publish(ctx, targetChannel, message); err != nil {
		return false, err
	}
	return true, nil
}
