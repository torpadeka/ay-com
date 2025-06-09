package model

import (
	"time"
)

type User struct {
	ID                   int       `gorm:"primaryKey;autoIncrement"`
	Name                 string    `gorm:"not null;check:length(name) > 4;check:name ~ '^[a-zA-Z ]+$'"`
	Username             string    `gorm:"not null;unique;size:50"`
	Email                string    `gorm:"not null;unique;size:255"`
	PasswordHash         string    `gorm:"size:255"` // Removed not null
	Gender               string    `gorm:"not null;check:gender IN ('male', 'female', 'unknown');size:10"`
	DateOfBirth          time.Time `gorm:"not null;check:age(date_of_birth) >= interval '13 years'"`
	ProfilePictureURL    string    `gorm:"size:255"`
	BannerURL            string    `gorm:"size:255"`
	Bio                  string    `gorm:"type:text"`
	CreatedAt            time.Time `gorm:"default:current_timestamp"`
	UpdatedAt            time.Time `gorm:"default:current_timestamp"`
	IsBanned             bool      `gorm:"default:false"`
	IsPremium            bool      `gorm:"default:false"`
	IsPrivate            bool      `gorm:"default:false"`
	RegistrationVerified bool      `gorm:"default:false"`
	SecurityQuestion     string    `gorm:"size:255"`
	SecurityAnswerHash   string    `gorm:"size:255"`
	Deactivated          bool      `gorm:"default:false"`
	NewsletterSubscribed bool      `gorm:"default:false"`
	IsAdmin              bool      `gorm:"default:false"`

	// Many-to-many relationships for following
	Followers []User `gorm:"many2many:follows;foreignKey:ID;joinForeignKey:FollowerID;References:ID;joinReferences:FollowingID"`
	Following []User `gorm:"many2many:follows;foreignKey:ID;joinForeignKey:FollowingID;References:ID;joinReferences:FollowerID"`
}

type Follow struct {
	ID          int       `gorm:"primaryKey;autoIncrement"`
	FollowerID  int       `gorm:"not null;index:idx_follower_following,unique"` // User who is following
	FollowingID int       `gorm:"not null;index:idx_follower_following,unique"` // User being followed
	CreatedAt   time.Time `gorm:"default:current_timestamp"`
	UpdatedAt   time.Time `gorm:"default:current_timestamp"`

	// Foreign keys (optional, GORM will handle this via the many-to-many)
	Follower  User `gorm:"foreignKey:FollowerID;references:ID"`
	Following User `gorm:"foreignKey:FollowingID;references:ID"`
}

type RefreshToken struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    int       `gorm:"index"`
	Token     string    `gorm:"unique;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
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
