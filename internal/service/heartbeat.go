package service

import (
	"context"
	"fmt"

	"github.com/KhaledMo94/go-chat/internal/repository"
)

// HeartbeatService defines the heartbeat operations used by HTTP handlers.
type HeartbeatService interface {
	Store(ctx context.Context, userID int64) error
	Online(ctx context.Context, userID int64) (bool, error)
}

type heartbeatService struct {
	store repository.HeartbeatStore
}

// NewHeartbeatService returns a service for tracking app presence.
func NewHeartbeatService(store repository.HeartbeatStore) HeartbeatService {
	return &heartbeatService{store: store}
}

// Store marks the authenticated user's app as open.
func (s *heartbeatService) Store(ctx context.Context, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("store heartbeat: user id is required")
	}
	return s.store.Store(ctx, userID)
}

// Online reports whether the user's app-presence heartbeat is still live.
func (s *heartbeatService) Online(ctx context.Context, userID int64) (bool, error) {
	if userID < 1 {
		return false, fmt.Errorf("heartbeat online: user id is required")
	}
	online, err := s.store.Online(ctx, userID)
	if err != nil {
		return false, err
	}
	return online, nil
}
