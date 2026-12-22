package repository

import (
	"context"

	"github.com/KhaledMo94/go-chat/internal/model"
)

// UserRetriever reads users.
type UserRetriever interface {
	GetAll(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id int64) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByBearerToken(ctx context.Context, token string) (model.User, error)
}

// UserEmailRetriever loads multiple users by email address in one query.
type UserEmailRetriever interface {
	GetByEmails(ctx context.Context, emails []string) ([]model.User, error)
}

// UserCreator inserts a user.
type UserCreator interface {
	Create(ctx context.Context, user *model.User) error
}

// UserUpdater saves changes to an existing user.
type UserUpdater interface {
	Update(ctx context.Context, user *model.User) error
}

// UserRemover deletes a user by id.
type UserRemover interface {
	Delete(ctx context.Context, id int64) error
}
