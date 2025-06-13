package model

import (
	"time"

	"gorm.io/gorm"
)

type ChatRoom struct {
	gorm.Model
	ID              uint                  `gorm:"primaryKey"`
	Name            string                `gorm:"type:varchar(255)"`
	CreatorID       int                   `gorm:"not null"` // Foreign key to UserID in Users microservice
	IsDirectMessage bool                  `gorm:"default:false"`
	Participants    []ChatRoomParticipant `gorm:"foreignKey:ChatRoomID"`
	CreatedAt       time.Time             `gorm:"autoCreateTime"`
	UpdatedAt       time.Time             `gorm:"autoUpdateTime"`
	DeletedAt       *time.Time            `gorm:"index"`
}

type ChatRoomParticipant struct {
	ChatRoomID uint `gorm:"primaryKey"`
	UserID     int  `gorm:"primaryKey"` // Foreign key to UserID in Users microservice
	JoinedAt   time.Time
}

type Message struct {
	gorm.Model
	ID         uint       `gorm:"primaryKey"`
	ChatRoomID uint       `gorm:"index"`
	UserID     int        `gorm:"not null"` // Foreign key to UserID in Users microservice
	Content    string     `gorm:"type:text;not null"`
	MediaURLs  []string   `gorm:"type:jsonb"`
	CreatedAt  time.Time  `gorm:"autoCreateTime"`
	UpdatedAt  time.Time  `gorm:"autoUpdateTime"`
	DeletedAt  *time.Time `gorm:"index"`
	IsRead     bool       `gorm:"default:false"`
	IsUnsent   bool       `gorm:"default:false"`
}
