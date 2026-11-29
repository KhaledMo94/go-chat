package repository

import (
	"context"

	"github.com/KhaledMo94/go-chat/internal/model"
)

// MessageCreator inserts a message.
type MessageCreator interface {
	Create(ctx context.Context, message *model.Message) error
}

// MessageRetriever reads messages.
type MessageRetriever interface {
	GetByID(ctx context.Context, id int64) (model.Message, error)
	ListByChatID(ctx context.Context, chatID int64) ([]model.Message, error)
}

// MessageRemover deletes a message by id.
type MessageRemover interface {
	Delete(ctx context.Context, id int64) error
}
