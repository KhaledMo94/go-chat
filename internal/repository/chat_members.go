package repository

import "context"

// ChatMemberCache changes the cached membership set for a chat.
type ChatMemberCache interface {
	Create(ctx context.Context, chatID int64, userIDs []int64) error
	Delete(ctx context.Context, chatID int64) error
}

// ChatMemberAuthorizer checks whether a user may access a chat.
type ChatMemberAuthorizer interface {
	IsMember(ctx context.Context, chatID, userID int64) (bool, error)
}
