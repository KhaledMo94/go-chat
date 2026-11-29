package model

// ChatUser is the chat_users pivot. The primary key is (chat_id, user_id).
type ChatUser struct {
	ChatID int64 `json:"chat_id" gorm:"primaryKey;autoIncrement:false"`
	UserID int64 `json:"user_id" gorm:"primaryKey;autoIncrement:false"`
}

func (ChatUser) TableName() string { return "chat_users" }
