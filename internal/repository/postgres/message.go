package postgres

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	pg "github.com/KhaledMo94/go-chat/internal/config/postgres"
	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// MessageRepository persists messages.
type MessageRepository struct {
	db *pg.DB
}

// NewMessageRepository returns a message repository backed by Postgres.
func NewMessageRepository(db *pg.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

var (
	_ repository.MessageCreator   = (*MessageRepository)(nil)
	_ repository.MessageRetriever = (*MessageRepository)(nil)
	_ repository.MessageRemover   = (*MessageRepository)(nil)
)

func (r *MessageRepository) Create(ctx context.Context, message *model.Message) error {
	if message == nil {
		return fmt.Errorf("create message: message is nil")
	}
	if err := r.db.WithContext(ctx).Create(message).Error; err != nil {
		return fmt.Errorf("create message: %w", err)
	}
	return nil
}

func (r *MessageRepository) GetByID(ctx context.Context, id int64) (model.Message, error) {
	var message model.Message
	err := r.db.WithContext(ctx).First(&message, id).Error
	if err != nil {
		return model.Message{}, fmt.Errorf("get message %d: %w", id, err)
	}
	return message, nil
}

func (r *MessageRepository) ListByChatID(ctx context.Context, chatID int64) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.WithContext(ctx).Where("chat_id = ?", chatID).Order("id ASC").Find(&messages).Error
	if err != nil {
		return nil, fmt.Errorf("list messages for chat %d: %w", chatID, err)
	}
	return messages, nil
}

func (r *MessageRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Delete(&model.Message{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete message %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("delete message %d: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}
