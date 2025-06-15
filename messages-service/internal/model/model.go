package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type JSONB []string

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil // Return NULL for empty slice
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(src interface{}) error {
	if src == nil {
		*j = nil
		return nil
	}
	return json.Unmarshal(src.([]byte), j)
}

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
	MediaURLs  JSONB      `gorm:"type:jsonb"`
	CreatedAt  time.Time  `gorm:"autoCreateTime"`
	UpdatedAt  time.Time  `gorm:"autoUpdateTime"`
	DeletedAt  *time.Time `gorm:"index"`
	IsRead     bool       `gorm:"default:false"`
	IsUnsent   bool       `gorm:"default:false"`
}
