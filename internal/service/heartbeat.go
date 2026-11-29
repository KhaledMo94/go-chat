package service

import (
	"context"
	"fmt"

	"github.com/KhaledMo94/go-chat/internal/repository"
)

// HeartbeatService stores and reads a user's heartbeat.
type HeartbeatService struct {
	store repository.HeartbeatStore
}

// NewHeartbeatService returns a heartbeat service.
func NewHeartbeatService(store repository.HeartbeatStore) *HeartbeatService {
	return &HeartbeatService{store: store}
}

// Store refreshes the heartbeat for a user id.
func (s *HeartbeatService) Store(ctx context.Context, userID int64) error {
	if userID < 1 {
		return fmt.Errorf("store heartbeat: user id is required")
	}
	return s.store.Store(ctx, userID)
}

// Get reads the heartbeat stored for a user id.
func (s *HeartbeatService) Get(ctx context.Context, userID int64) (string, error) {
	if userID < 1 {
		return "", fmt.Errorf("get heartbeat: user id is required")
	}
	value, err := s.store.Get(ctx, userID)
	if err != nil {
		return "", err
	}
	return value, nil
}

// Online reports whether the user has a live heartbeat.
func (s *HeartbeatService) Online(ctx context.Context, userID int64) (bool, error) {
	if userID < 1 {
		return false, fmt.Errorf("heartbeat online: user id is required")
	}
	online, err := s.store.Online(ctx, userID)
	if err != nil {
		return false, err
	}
	return online, nil
}
