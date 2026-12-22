package repository

import (
	"context"
	"errors"

	"github.com/KhaledMo94/go-chat/internal/model"
)

var ErrChatNameTaken = errors.New("chat name already exists")

// ChatCreator inserts a chat.
type ChatCreator interface {
	NameExists(ctx context.Context, name string) (bool, error)
	Create(ctx context.Context, chat *model.Chat, userIDs []int64) error
}

// ChatLister reads chats for a user.
type ChatLister interface {
	ListByUserID(ctx context.Context, userID int64) ([]model.Chat, error)
}

// ChatRemover deletes a chat by id.
type ChatRemover interface {
	Delete(ctx context.Context, id int64) error
}
