package service

import (
	"context"
	"fmt"

	"github.com/KhaledMo94/go-chat/internal/repository"
)

// ConnectionHeartbeatService tracks which server owns a user's TCP connection.
type ConnectionHeartbeatService interface {
	Store(ctx context.Context, userID int64) error
	Get(ctx context.Context, userID int64) (string, error)
	GetServerChannel(ctx context.Context, userID int64) (string, error)
}

type connectionHeartbeatService struct {
	store    repository.ConnectionHeartbeatStore
	serverID string
}

// NewConnectionHeartbeatService returns a service for this server instance.
func NewConnectionHeartbeatService(
	store repository.ConnectionHeartbeatStore,
	serverID string,
) ConnectionHeartbeatService {
	return &connectionHeartbeatService{store: store, serverID: serverID}
}

// Store records that this server owns the user's live TCP connection.
func (s *connectionHeartbeatService) Store(ctx context.Context, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("store connection heartbeat: user id is required")
	}
	if s.serverID == "" {
		return fmt.Errorf("store connection heartbeat: server id is required")
	}
	return s.store.Store(ctx, userID, s.serverID)
}

// Get returns the server currently recorded for a user's TCP connection.
func (s *connectionHeartbeatService) Get(ctx context.Context, userID int64) (string, error) {
	if userID < 1 {
		return "", fmt.Errorf("get connection heartbeat: user id is required")
	}
	return s.store.Get(ctx, userID)
}

// GetServerChannel resolves a user's live connection to its server Pub/Sub channel.
func (s *connectionHeartbeatService) GetServerChannel(ctx context.Context, userID int64) (string, error) {
	if userID < 1 {
		return "", fmt.Errorf("get connection heartbeat channel: user id is required")
	}
	return s.store.GetServerChannel(ctx, userID)
}
