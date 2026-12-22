package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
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
	_ repository.ChatLister  = (*ChatRepository)(nil)
	_ repository.ChatRemover = (*ChatRepository)(nil)
)

func (r *ChatRepository) NameExists(ctx context.Context, name string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Chat{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return false, fmt.Errorf("check chat name: %w", err)
	}
	return count > 0, nil
}

func (r *ChatRepository) Create(ctx context.Context, chat *model.Chat, userIDs []int64) error {
	if chat == nil {
		return fmt.Errorf("create chat: chat is nil")
	}
	if len(userIDs) == 0 {
		return fmt.Errorf("create chat: at least one user is required")
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Users", "Messages").Create(chat).Error; err != nil {
			if isChatNameConflict(err) {
				return repository.ErrChatNameTaken
			}
			return fmt.Errorf("create chat: %w", err)
		}

		memberships := make([]model.ChatUser, 0, len(userIDs))
		for _, userID := range userIDs {
			memberships = append(memberships, model.ChatUser{ChatID: chat.ID, UserID: userID})
		}
		if err := tx.Create(&memberships).Error; err != nil {
			return fmt.Errorf("create chat users: %w", err)
		}
		return nil
	})
}

func isChatNameConflict(err error) bool {
	var postgresErr *pgconn.PgError
	return errors.As(err, &postgresErr) &&
		postgresErr.Code == "23505" &&
		postgresErr.ConstraintName == "chats_name_key"
}

func (r *ChatRepository) ListByUserID(ctx context.Context, userID int64) ([]model.Chat, error) {
	if userID < 1 {
		return nil, fmt.Errorf("list chats: user ID is required")
	}

	var chats []model.Chat
	err := r.db.WithContext(ctx).
		Joins("JOIN chat_users ON chat_users.chat_id = chats.id").
		Where("chat_users.user_id = ?", userID).
		Preload("Users", func(db *gorm.DB) *gorm.DB { return db.Select("id") }).
		Order("chats.id ASC").
		Find(&chats).Error
	if err != nil {
		return nil, fmt.Errorf("list chats for user %d: %w", userID, err)
	}
	return chats, nil
}

// ListAll returns every chat ordered by ID.
func (r *ChatRepository) ListAll(ctx context.Context) ([]model.Chat, error) {
	var chats []model.Chat
	if err := r.db.WithContext(ctx).Preload("Users").Order("id ASC").Find(&chats).Error; err != nil {
		return nil, fmt.Errorf("list chats: %w", err)
	}
	return chats, nil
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
