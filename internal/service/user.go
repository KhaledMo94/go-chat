package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// UserService applies user rules and stores users through repositories.
type UserService struct {
	retriever repository.UserRetriever
	creator   repository.UserCreator
	updater   repository.UserUpdater
	remover   repository.UserRemover
}

// NewUserService returns a user service.
func NewUserService(
	retriever repository.UserRetriever,
	creator repository.UserCreator,
	updater repository.UserUpdater,
	remover repository.UserRemover,
) *UserService {
	return &UserService{
		retriever: retriever,
		creator:   creator,
		updater:   updater,
		remover:   remover,
	}
}

// GetByID returns the user with id.
func (s *UserService) GetByID(ctx context.Context, id int64) (model.User, error) {
	if id < 1 {
		return model.User{}, fmt.Errorf("get user: id is required")
	}
	user, err := s.retriever.GetByID(ctx, id)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

// GetAll returns all users ordered by ID.
func (s *UserService) GetAll(ctx context.Context) ([]model.User, error) {
	return s.retriever.GetAll(ctx)
}

// GetByBearerToken returns the user for a plain bearer token.
func (s *UserService) GetByBearerToken(ctx context.Context, token string) (model.User, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return model.User{}, fmt.Errorf("get user: bearer token is required")
	}
	user, err := s.retriever.GetByBearerToken(ctx, token)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

// GetByEmail returns the user with email.
func (s *UserService) GetByEmail(ctx context.Context, email string) (model.User, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return model.User{}, fmt.Errorf("get user: email is required")
	}
	user, err := s.retriever.GetByEmail(ctx, email)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

// Create inserts a user.
func (s *UserService) Create(ctx context.Context, user *model.User) error {
	if err := validateUser(user); err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return s.creator.Create(ctx, user)
}

// Update saves an existing user.
func (s *UserService) Update(ctx context.Context, user *model.User) error {
	if user == nil || user.ID < 1 {
		return fmt.Errorf("update user: id is required")
	}
	if err := validateUser(user); err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	return s.updater.Update(ctx, user)
}

// Delete removes the user with id.
func (s *UserService) Delete(ctx context.Context, id int64) error {
	if id < 1 {
		return fmt.Errorf("delete user: id is required")
	}
	return s.remover.Delete(ctx, id)
}

func validateUser(user *model.User) error {
	if user == nil {
		return fmt.Errorf("user is nil")
	}
	user.Name = strings.TrimSpace(user.Name)
	user.Email = strings.TrimSpace(user.Email)
	if user.Name == "" {
		return fmt.Errorf("name is required")
	}
	if user.Email == "" {
		return fmt.Errorf("email is required")
	}
	if user.Password == "" {
		return fmt.Errorf("password is required")
	}
	return nil
}
