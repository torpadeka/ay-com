package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID                   int            `gorm:"primaryKey;autoIncrement"`
	Name                 string         `gorm:"not null;check:length(name) > 4;check:name ~ '^[a-zA-Z ]+$'"`
	Username             string         `gorm:"not null;unique;size:50"`
	Email                string         `gorm:"not null;unique;size:255"`
	PasswordHash         string         `gorm:"size:255"` // Removed not null
	Gender               string         `gorm:"not null;check:gender IN ('male', 'female', 'unknown');size:10"`
	DateOfBirth          time.Time      `gorm:"not null;check:age(date_of_birth) >= interval '13 years'"`
	ProfilePictureURL    string         `gorm:"size:255"`
	BannerURL            string         `gorm:"size:255"`
	Bio                  string         `gorm:"type:text"`
	CreatedAt            time.Time      `gorm:"default:current_timestamp"`
	UpdatedAt            time.Time      `gorm:"default:current_timestamp"`
	IsBanned             bool           `gorm:"default:false"`
	IsPremium            bool           `gorm:"default:false"`
	IsPrivate            bool           `gorm:"default:false"`
	RegistrationVerified bool           `gorm:"default:false"`
	SecurityQuestion     string         `gorm:"size:255"`
	SecurityAnswerHash   string         `gorm:"size:255"`
	DeletedAt            gorm.DeletedAt `gorm:"index"`
	NewsletterSubscribed bool           `gorm:"default:false"`
}

type RefreshToken struct {
	Token     string    `gorm:"primaryKey;size:255"`
	UserID    int       `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID"`
	Expiry    time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"default:current_timestamp"`
}

type VerificationCode struct {
	ID        int       `gorm:"primaryKey"`
	UserID    int       `gorm:"index;not null"`
	Code      string    `gorm:"not null"`
	Used      bool      `gorm:"default:false"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type GoogleAuth struct {
	ID        int       `gorm:"primaryKey;autoIncrement"` // Added auto-incrementing ID
	GoogleID  string    `gorm:"not null;unique;size:255"` // Google's unique user ID
	UserID    int       `gorm:"not null;index"`           // Foreign key to User
	User      User      `gorm:"foreignKey:UserID"`        // GORM relation
	CreatedAt time.Time `gorm:"default:current_timestamp"`
	UpdatedAt time.Time `gorm:"default:current_timestamp"`
}
