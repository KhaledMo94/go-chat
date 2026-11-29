package user

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/KhaledMo94/go-chat/internal/model"
)

// GenerateBearerToken returns a random token stored as plain text.
func GenerateBearerToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate bearer token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// SetBearerToken writes a new bearer token onto the user.
func SetBearerToken(user *model.User) error {
	if user == nil {
		return fmt.Errorf("set bearer token: user is nil")
	}
	token, err := GenerateBearerToken()
	if err != nil {
		return err
	}
	user.BearerToken = &token
	return nil
}

// StringPtr returns a pointer to a trimmed string.
// An empty string returns nil so optional columns stay empty.
func StringPtr(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
