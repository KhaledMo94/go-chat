package handler

import (
	"context"
	"errors"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"

	"github.com/KhaledMo94/go-chat/internal/logger"
	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/service"
	"github.com/KhaledMo94/go-chat/internal/user"
)

type chatService interface {
	Create(ctx context.Context, input service.CreateChatInput) (model.Chat, error)
	ListForUser(ctx context.Context, userID int64) ([]model.Chat, error)
}

// Chat handles chat endpoints.
type Chat struct {
	service chatService
}

// NewChat returns the chat handler.
func NewChat(service chatService) *Chat {
	return &Chat{service: service}
}

type createChatRequest struct {
	Name       string   `json:"name"`
	UserEmails []string `json:"user_emails"`
}

type chatResponse struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	UserIDs []int64 `json:"user_ids"`
}

// List returns chats that include the authenticated user.
func (h *Chat) List(c *gin.Context) {
	currentUser, ok := user.FromContext(c.Request.Context())
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authenticated user"})
		return
	}

	chats, err := h.service.ListForUser(c.Request.Context(), currentUser.ID)
	if err != nil {
		logger.Error("list chats", "error", err, "user_id", currentUser.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list chats"})
		return
	}

	response := make([]chatResponse, 0, len(chats))
	for _, chat := range chats {
		userIDs := make([]int64, 0, len(chat.Users))
		for _, participant := range chat.Users {
			userIDs = append(userIDs, participant.ID)
		}
		sort.Slice(userIDs, func(i, j int) bool { return userIDs[i] < userIDs[j] })
		response = append(response, chatResponse{
			ID:      chat.ID,
			Name:    chat.Name,
			UserIDs: userIDs,
		})
	}

	c.JSON(http.StatusOK, response)
}

// Create handles POST /chats for the authenticated user.
func (h *Chat) Create(c *gin.Context) {
	creator, ok := user.FromContext(c.Request.Context())
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authenticated user"})
		return
	}

	var request createChatRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat request"})
		return
	}
	logger.Info("create chat request", "creator_id", creator.ID, "request", request)

	input := service.CreateChatInput{
		Name:       request.Name,
		Creator:    creator,
		UserEmails: request.UserEmails,
	}
	logger.Info("create chat service input", "creator_id", creator.ID, "name", input.Name, "user_emails", input.UserEmails)

	chat, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrChatNameTaken) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrInvalidChatInput) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		logger.Error("create chat", "error", err, "creator_id", creator.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create chat"})
		return
	}

	userIDs := make([]int64, 0, len(chat.Users))
	for _, participant := range chat.Users {
		userIDs = append(userIDs, participant.ID)
	}
	response := chatResponse{
		ID:      chat.ID,
		Name:    chat.Name,
		UserIDs: userIDs,
	}
	logger.Info("create chat response", "response", response)
	c.JSON(http.StatusCreated, response)
}
