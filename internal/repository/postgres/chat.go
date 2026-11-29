package postgres

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	pg "github.com/KhaledMo94/go-chat/internal/config/postgres"
	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// ChatRepository persists chats.
type ChatRepository struct {
	db *pg.DB
}

// NewChatRepository returns a chat repository backed by Postgres.
func NewChatRepository(db *pg.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

var (
	_ repository.ChatCreator = (*ChatRepository)(nil)
	_ repository.ChatRemover = (*ChatRepository)(nil)
)

func (r *ChatRepository) Create(ctx context.Context, chat *model.Chat) error {
	if chat == nil {
		return fmt.Errorf("create chat: chat is nil")
	}
	if err := r.db.WithContext(ctx).Create(chat).Error; err != nil {
		return fmt.Errorf("create chat: %w", err)
	}
	return nil
}

func (r *ChatRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Delete(&model.Chat{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete chat %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("delete chat %d: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}
