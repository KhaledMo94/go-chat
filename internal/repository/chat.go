package repository

import (
	"context"

	"github.com/KhaledMo94/go-chat/internal/model"
)

// ChatCreator inserts a chat.
type ChatCreator interface {
	Create(ctx context.Context, chat *model.Chat) error
}

// ChatRemover deletes a chat by id.
type ChatRemover interface {
	Delete(ctx context.Context, id int64) error
}
