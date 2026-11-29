package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// MessageService applies message rules and stores messages through repositories.
type MessageService struct {
	creator   repository.MessageCreator
	retriever repository.MessageRetriever
	remover   repository.MessageRemover
}

// NewMessageService returns a message service.
func NewMessageService(
	creator repository.MessageCreator,
	retriever repository.MessageRetriever,
	remover repository.MessageRemover,
) *MessageService {
	return &MessageService{
		creator:   creator,
		retriever: retriever,
		remover:   remover,
	}
}

// Create inserts a message in a chat.
func (s *MessageService) Create(ctx context.Context, message *model.Message) error {
	if message == nil {
		return fmt.Errorf("create message: message is nil")
	}
	message.Content = strings.TrimSpace(message.Content)
	if message.ChatID < 1 {
		return fmt.Errorf("create message: chat id is required")
	}
	if message.MessagerID < 1 {
		return fmt.Errorf("create message: messager id is required")
	}
	if message.Content == "" {
		return fmt.Errorf("create message: content is required")
	}
	return s.creator.Create(ctx, message)
}

// GetByID returns the message with id.
func (s *MessageService) GetByID(ctx context.Context, id int64) (model.Message, error) {
	if id < 1 {
		return model.Message{}, fmt.Errorf("get message: id is required")
	}
	message, err := s.retriever.GetByID(ctx, id)
	if err != nil {
		return model.Message{}, err
	}
	return message, nil
}

// ListByChatID returns messages in a chat, oldest first.
func (s *MessageService) ListByChatID(ctx context.Context, chatID int64) ([]model.Message, error) {
	if chatID < 1 {
		return nil, fmt.Errorf("list messages: chat id is required")
	}
	messages, err := s.retriever.ListByChatID(ctx, chatID)
	if err != nil {
		return nil, err
	}
	return messages, nil
}

// Delete removes the message with id.
func (s *MessageService) Delete(ctx context.Context, id int64) error {
	if id < 1 {
		return fmt.Errorf("delete message: id is required")
	}
	return s.remover.Delete(ctx, id)
}
