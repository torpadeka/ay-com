package model

import (
	"time"

	"gorm.io/gorm"
)

type Thread struct {
	gorm.Model
	UserID           int    `gorm:"not null"`
	Content          string `gorm:"type:text"`
	ScheduledAt      *time.Time
	IsAdvertisement  bool   `gorm:"default:false"`
	ReplyToThreadID  *int   `gorm:"default:null"`
	RepostOfThreadID *int   `gorm:"default:null"`
	RepostText       string `gorm:"type:text;default:null"`
	Categories       string `gorm:"type:text"`
	ReplyPolicy      string `gorm:"type:reply_policy_enum;default:'Everyone'"` // Use the defined enum type
	LikeCount        int    `gorm:"default:0"`
	RepostCount      int    `gorm:"default:0"`
	BookmarkCount    int    `gorm:"default:0"`
	IsPinned         bool   `gorm:"default:false"`
}

type Poll struct {
	gorm.Model
	ThreadID int `gorm:"not null;unique"` // One poll per thread
	Question string
	Options  string `gorm:"type:text"` // JSON or comma-separated list of options
	Votes    string `gorm:"type:text"` // JSON or comma-separated vote counts per option
}

type File struct {
	gorm.Model
	ThreadID   int    `gorm:"not null"`
	FileURL    string `gorm:"not null"`                     // Supabase URL to the file
	FileType   string `gorm:"type:file_type_enum;not null"` // Use the defined enum type
	OrderIndex int    `gorm:"not null"`                     // Order of file in the thread's media grid
}
