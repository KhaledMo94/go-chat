package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/KhaledMo94/go-chat/internal/logger"
	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

var ErrInvalidChatInput = errors.New("invalid chat input")
var ErrChatNameTaken = errors.New("chat name already exists")

// ChatService applies chat rules and stores chats through repositories.
type ChatService struct {
	creator repository.ChatCreator
	lister  repository.ChatLister
	remover repository.ChatRemover
	users   repository.UserEmailRetriever
	members repository.ChatMemberCache
	hub     ChatRegistry
}

// ChatRegistry keeps the in-memory hub synchronized with persisted chats.
type ChatRegistry interface {
	AddChat(chat model.Chat)
	RemoveChat(id int64)
}

// CreateChatInput contains the authenticated creator and other participants for a new chat.
type CreateChatInput struct {
	Name       string
	Creator    model.User
	UserEmails []string
}

// NewChatService returns a chat service.
func NewChatService(
	creator repository.ChatCreator,
	lister repository.ChatLister,
	remover repository.ChatRemover,
	users repository.UserEmailRetriever,
	members repository.ChatMemberCache,
	hub ChatRegistry,
) *ChatService {
	return &ChatService{
		creator: creator,
		lister:  lister,
		remover: remover,
		users:   users,
		members: members,
		hub:     hub,
	}
}

// Create validates and persists a chat, then adds it to the hub.
func (s *ChatService) Create(ctx context.Context, input CreateChatInput) (model.Chat, error) {
	if input.Creator.ID < 1 {
		return model.Chat{}, invalidChat("creator ID is required")
	}
	if len(input.UserEmails) == 0 {
		return model.Chat{}, invalidChat("at least one other user is required")
	}

	emails := make([]string, 0, len(input.UserEmails))
	seenEmails := make(map[string]struct{}, len(input.UserEmails))
	for _, email := range input.UserEmails {
		email = strings.TrimSpace(email)
		if email == "" {
			return model.Chat{}, invalidChat("user emails must not be empty")
		}
		key := strings.ToLower(email)
		if _, exists := seenEmails[key]; exists {
			return model.Chat{}, invalidChat("user emails must be unique")
		}
		seenEmails[key] = struct{}{}
		emails = append(emails, email)
	}

	participants, err := s.users.GetByEmails(ctx, emails)
	if err != nil {
		return model.Chat{}, fmt.Errorf("get chat participants: %w", err)
	}
	if len(participants) != len(emails) {
		return model.Chat{}, invalidChat("one or more users do not exist")
	}

	participants = append(participants, input.Creator)
	sort.Slice(participants, func(i, j int) bool { return participants[i].ID < participants[j].ID })
	participantIDs := make([]int64, 0, len(participants))
	seen := make(map[int64]struct{}, len(participants))
	for _, participant := range participants {
		if participant.ID < 1 {
			return model.Chat{}, invalidChat("participant IDs must be positive")
		}
		if _, exists := seen[participant.ID]; exists {
			return model.Chat{}, invalidChat("user emails must be unique and exclude the creator")
		}
		seen[participant.ID] = struct{}{}
		participantIDs = append(participantIDs, participant.ID)
	}

	chat := model.Chat{Users: participants}
	if chat.IsSingular() {
		chat.Name = chat.GeneratedName()
	} else {
		chat.Name = strings.TrimSpace(input.Name)
		if chat.Name == "" {
			return model.Chat{}, invalidChat("group chat name is required")
		}
	}

	exists, err := s.creator.NameExists(ctx, chat.Name)
	if err != nil {
		return model.Chat{}, fmt.Errorf("check chat name: %w", err)
	}
	if exists {
		return model.Chat{}, ErrChatNameTaken
	}

	if err := s.creator.Create(ctx, &chat, participantIDs); err != nil {
		if errors.Is(err, repository.ErrChatNameTaken) {
			return model.Chat{}, ErrChatNameTaken
		}
		return model.Chat{}, fmt.Errorf("create chat: %w", err)
	}
	if err := s.members.Create(ctx, chat.ID, participantIDs); err != nil {
		logger.Error("cache chat members after create", "error", err, "chat_id", chat.ID)
	}
	s.hub.AddChat(chat)
	return chat, nil
}

// ListForUser returns chats that include the given user.
func (s *ChatService) ListForUser(ctx context.Context, userID int64) ([]model.Chat, error) {
	if userID < 1 {
		return nil, fmt.Errorf("list chats: user ID is required")
	}
	return s.lister.ListByUserID(ctx, userID)
}

// Delete removes a persisted chat, then removes it from the hub.
func (s *ChatService) Delete(ctx context.Context, id int64) error {
	if id < 1 {
		return fmt.Errorf("delete chat: id is required")
	}
	if err := s.remover.Delete(ctx, id); err != nil {
		return err
	}
	if err := s.members.Delete(ctx, id); err != nil {
		logger.Error("invalidate chat members after delete", "error", err, "chat_id", id)
	}
	s.hub.RemoveChat(id)
	return nil
}

func invalidChat(message string) error {
	return fmt.Errorf("%w: %s", ErrInvalidChatInput, message)
}
