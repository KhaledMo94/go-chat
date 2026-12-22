package model

import (
	"sort"
	"strings"
)

// Chat is a row in chats.
type Chat struct {
	ID       int64     `json:"id" gorm:"primaryKey"`
	Name     string    `json:"name" gorm:"not null"`
	Users    []User    `json:"users,omitempty" gorm:"many2many:chat_users;foreignKey:ID;joinForeignKey:ChatID;References:ID;joinReferences:UserID;constraint:OnDelete:CASCADE"`
	Messages []Message `json:"messages,omitempty" gorm:"foreignKey:ChatID;constraint:OnDelete:CASCADE"`
}

func (Chat) TableName() string { return "chats" }

// IsSingular reports whether this chat has exactly two members.
func (c Chat) IsSingular() bool {
	return len(c.Users) == 2
}

// GeneratedName joins member emails ordered by their user IDs.
func (c Chat) GeneratedName() string {
	users := append([]User(nil), c.Users...)
	sort.Slice(users, func(i, j int) bool { return users[i].ID < users[j].ID })
	emails := make([]string, 0, len(users))
	for _, user := range users {
		emails = append(emails, user.Email)
	}
	return strings.Join(emails, "_")
}

// HasGeneratedName reports whether Name matches the generated member-email name.
func (c Chat) HasGeneratedName() bool {
	generatedName := c.GeneratedName()
	return c.IsSingular() && generatedName != "" && c.Name == generatedName
}
