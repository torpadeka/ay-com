package model

import (
	"time"

	"gorm.io/gorm"
)

// ReplyPolicyEnum defines the possible values for the reply_policy enum.
type ReplyPolicyEnum string

const (
	ReplyPolicyEnumEveryone          ReplyPolicyEnum = "Everyone"
	ReplyPolicyEnumAccountsYouFollow ReplyPolicyEnum = "AccountsYouFollow"
	ReplyPolicyEnumVerifiedAccounts  ReplyPolicyEnum = "VerifiedAccounts"
)

// FileTypeEnum defines the possible values for the file_type enum.
type FileTypeEnum string

const (
	FileTypeEnumImage FileTypeEnum = "image"
	FileTypeEnumGIF   FileTypeEnum = "gif"
	FileTypeEnumVideo FileTypeEnum = "video"
)

type Thread struct {
	gorm.Model
	UserID           int
	Content          string
	ScheduledAt      *time.Time
	IsAdvertisement  bool
	ReplyToThreadID  *int
	RepostOfThreadID *int
	RepostText       string
	Categories       string
	ReplyPolicy      ReplyPolicyEnum
	LikeCount        int
	RepostCount      int
	BookmarkCount    int
	IsPinned         bool
	PollData         Poll   `gorm:"foreignKey:ThreadID"`
	FilesData        []File `gorm:"foreignKey:ThreadID"`
}

type Poll struct {
	gorm.Model
	ThreadID int
	Question string
	Options  string
	Votes    string
}

type File struct {
	gorm.Model
	ThreadID   int
	FileURL    string
	FileType   string `gorm:"type:file_type_enum;not null"`
	OrderIndex int
}

type Like struct {
	gorm.Model
	UserID   int `gorm:"index:idx_user_thread,unique"`
	ThreadID int `gorm:"index:idx_user_thread,unique"`
}

type Bookmark struct {
	gorm.Model
	UserID   int `gorm:"index:idx_user_thread,unique"`
	ThreadID int `gorm:"index:idx_user_thread,unique"`
}
