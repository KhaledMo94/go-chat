package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// ChatService applies chat rules and stores chats through repositories.
type ChatService struct {
	creator repository.ChatCreator
	remover repository.ChatRemover
}

// NewChatService returns a chat service.
func NewChatService(creator repository.ChatCreator, remover repository.ChatRemover) *ChatService {
	return &ChatService{creator: creator, remover: remover}
}

// Create inserts a chat.
func (s *ChatService) Create(ctx context.Context, chat *model.Chat) error {
	if chat == nil {
		return fmt.Errorf("create chat: chat is nil")
	}
	chat.Name = strings.TrimSpace(chat.Name)
	if chat.Name == "" {
		return fmt.Errorf("create chat: name is required")
	}
	return s.creator.Create(ctx, chat)
}

// Delete removes the chat with id.
func (s *ChatService) Delete(ctx context.Context, id int64) error {
	if id < 1 {
		return fmt.Errorf("delete chat: id is required")
	}
	return s.remover.Delete(ctx, id)
}
