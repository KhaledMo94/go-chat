package model

// User is a row in users.
type User struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"not null"`
	Email       string    `json:"email" gorm:"not null;uniqueIndex"`
	Password    string    `json:"-" gorm:"not null"`
	Image       *string   `json:"image"`
	BearerToken *string   `json:"-" gorm:"column:bearer_token;uniqueIndex"`
	FCMToken    *string   `json:"fcm_token" gorm:"column:fcm_token"`
	Chats       []Chat    `json:"chats,omitempty" gorm:"many2many:chat_users;foreignKey:ID;joinForeignKey:UserID;References:ID;joinReferences:ChatID;constraint:OnDelete:CASCADE"`
	Messages    []Message `json:"messages,omitempty" gorm:"foreignKey:MessagerID;constraint:OnDelete:CASCADE"`
}

func (User) TableName() string { return "users" }
