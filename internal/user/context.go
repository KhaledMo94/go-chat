package user

import (
	"context"

	"github.com/KhaledMo94/go-chat/internal/model"
)

type contextKey struct{}

// WithContext stores the authenticated user on ctx.
func WithContext(ctx context.Context, u model.User) context.Context {
	return context.WithValue(ctx, contextKey{}, u)
}

// FromContext returns the authenticated user stored by the auth middleware.
func FromContext(ctx context.Context) (model.User, bool) {
	u, ok := ctx.Value(contextKey{}).(model.User)
	return u, ok
}
