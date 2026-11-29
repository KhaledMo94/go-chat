package model

// Message is a row in messages.
type Message struct {
	ID         int64  `json:"id" gorm:"primaryKey"`
	ChatID     int64  `json:"chat_id" gorm:"not null;index"`
	MessagerID int64  `json:"messager_id" gorm:"not null;index"`
	Content    string `json:"content" gorm:"not null"`
	Chat       Chat   `json:"chat,omitempty" gorm:"foreignKey:ChatID;references:ID;constraint:OnDelete:CASCADE"`
	Messager   User   `json:"messager,omitempty" gorm:"foreignKey:MessagerID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Message) TableName() string { return "messages" }
