package model

// Chat is a row in chats.
type Chat struct {
	ID       int64     `json:"id" gorm:"primaryKey"`
	Name     string    `json:"name" gorm:"not null"`
	Users    []User    `json:"users,omitempty" gorm:"many2many:chat_users;foreignKey:ID;joinForeignKey:ChatID;References:ID;joinReferences:UserID;constraint:OnDelete:CASCADE"`
	Messages []Message `json:"messages,omitempty" gorm:"foreignKey:ChatID;constraint:OnDelete:CASCADE"`
}

func (Chat) TableName() string { return "chats" }
