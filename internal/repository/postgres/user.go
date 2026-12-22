package postgres

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	pg "github.com/KhaledMo94/go-chat/internal/config/postgres"
	"github.com/KhaledMo94/go-chat/internal/model"
	"github.com/KhaledMo94/go-chat/internal/repository"
)

// UserRepository persists users.
type UserRepository struct {
	db *pg.DB
}

// NewUserRepository returns a user repository backed by Postgres.
func NewUserRepository(db *pg.DB) *UserRepository {
	return &UserRepository{db: db}
}

var (
	_ repository.UserRetriever      = (*UserRepository)(nil)
	_ repository.UserEmailRetriever = (*UserRepository)(nil)
	_ repository.UserCreator        = (*UserRepository)(nil)
	_ repository.UserUpdater        = (*UserRepository)(nil)
	_ repository.UserRemover        = (*UserRepository)(nil)
)

func (r *UserRepository) GetByID(ctx context.Context, id int64) (model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return model.User{}, fmt.Errorf("get user %d: %w", id, err)
	}
	return user, nil
}

func (r *UserRepository) GetAll(ctx context.Context) ([]model.User, error) {
	var users []model.User
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&users).Error; err != nil {
		return nil, fmt.Errorf("get all users: %w", err)
	}
	return users, nil
}

func (r *UserRepository) GetByEmails(ctx context.Context, emails []string) ([]model.User, error) {
	var users []model.User
	if len(emails) == 0 {
		return users, nil
	}
	if err := r.db.WithContext(ctx).Where("email IN ?", emails).Order("id ASC").Find(&users).Error; err != nil {
		return nil, fmt.Errorf("get users by emails: %w", err)
	}
	return users, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return model.User{}, fmt.Errorf("get user %s: %w", email, err)
	}
	return user, nil
}

func (r *UserRepository) GetByBearerToken(ctx context.Context, token string) (model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("bearer_token = ?", token).First(&user).Error
	if err != nil {
		return model.User{}, fmt.Errorf("get user by bearer token: %w", err)
	}
	return user, nil
}

func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	if user == nil {
		return fmt.Errorf("create user: user is nil")
	}
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *UserRepository) Update(ctx context.Context, user *model.User) error {
	if user == nil || user.ID == 0 {
		return fmt.Errorf("update user: id is required")
	}
	result := r.db.WithContext(ctx).Save(user)
	if result.Error != nil {
		return fmt.Errorf("update user %d: %w", user.ID, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("update user %d: %w", user.ID, gorm.ErrRecordNotFound)
	}
	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Delete(&model.User{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete user %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("delete user %d: %w", id, gorm.ErrRecordNotFound)
	}
	return nil
}
