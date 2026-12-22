package redis

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	goredis "github.com/redis/go-redis/v9"

	rds "github.com/KhaledMo94/go-chat/internal/config/redis"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// ChatMembersRepository stores authorized user IDs in a Redis set per chat.
type ChatMembersRepository struct {
	client *rds.Client
}

// NewChatMembersRepository returns a chat-members repository backed by Redis.
func NewChatMembersRepository(client *rds.Client) *ChatMembersRepository {
	return &ChatMembersRepository{client: client}
}

var (
	_ repository.ChatMemberCache      = (*ChatMembersRepository)(nil)
	_ repository.ChatMemberAuthorizer = (*ChatMembersRepository)(nil)
)

// Create atomically replaces the set of authorized users for chatID.
func (r *ChatMembersRepository) Create(ctx context.Context, chatID int64, userIDs []int64) error {
	if chatID < 1 {
		return fmt.Errorf("create chat members: chat ID is required")
	}
	if len(userIDs) == 0 {
		return fmt.Errorf("create chat members: at least one member is required")
	}

	members := make([]any, 0, len(userIDs))
	for _, userID := range userIDs {
		if userID < 1 {
			return fmt.Errorf("create chat members: user IDs must be positive")
		}
		members = append(members, strconv.FormatInt(userID, 10))
	}

	key := ChatMembersKey(chatID)
	_, err := r.client.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
		pipe.Del(ctx, key)
		pipe.SAdd(ctx, key, members...)
		return nil
	})
	if err != nil {
		return fmt.Errorf("create members for chat %d: %w", chatID, err)
	}
	return nil
}

// IsMember reports whether userID is authorized for chatID.
func (r *ChatMembersRepository) IsMember(ctx context.Context, chatID, userID int64) (bool, error) {
	if chatID < 1 || userID < 1 {
		return false, fmt.Errorf("check chat member: chat and user IDs must be positive")
	}

	member, err := r.client.SIsMember(ctx, ChatMembersKey(chatID), strconv.FormatInt(userID, 10)).Result()
	if err != nil {
		return false, fmt.Errorf("check user %d in chat %d: %w", userID, chatID, err)
	}
	return member, nil
}

// Members returns the authorized user IDs for chatID in ascending order.
func (r *ChatMembersRepository) Members(ctx context.Context, chatID int64) ([]int64, error) {
	if chatID < 1 {
		return nil, fmt.Errorf("get chat members: chat ID is required")
	}

	values, err := r.client.SMembers(ctx, ChatMembersKey(chatID)).Result()
	if err != nil {
		return nil, fmt.Errorf("get members for chat %d: %w", chatID, err)
	}

	userIDs := make([]int64, 0, len(values))
	for _, value := range values {
		userID, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse member ID %q for chat %d: %w", value, chatID, err)
		}
		userIDs = append(userIDs, userID)
	}
	sort.Slice(userIDs, func(i, j int) bool { return userIDs[i] < userIDs[j] })
	return userIDs, nil
}

// Delete removes the Redis key and all stored members for chatID.
func (r *ChatMembersRepository) Delete(ctx context.Context, chatID int64) error {
	if chatID < 1 {
		return fmt.Errorf("delete chat members: chat ID is required")
	}
	if err := r.client.Del(ctx, ChatMembersKey(chatID)).Err(); err != nil {
		return fmt.Errorf("delete members for chat %d: %w", chatID, err)
	}
	return nil
}
