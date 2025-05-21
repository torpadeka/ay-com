package model

import (
	"time"

	"gorm.io/gorm"
)

// ReplyPolicyEnum defines the possible values for the reply_policy enum.
type ReplyPolicyEnum string

const (
	ReplyPolicyEnumEveryone          ReplyPolicyEnum = "EVERYONE"
	ReplyPolicyEnumAccountsYouFollow ReplyPolicyEnum = "ACCOUNTS_YOU_FOLLOW"
	ReplyPolicyEnumVerifiedAccounts  ReplyPolicyEnum = "VERIFIED_ACCOUNTS"
	ReplyPolicyEnumOnlyMentioned     ReplyPolicyEnum = "ONLY_MENTIONED"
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
	ID               uint
	Poll             *Poll  `gorm:"foreignKey:ThreadID"`
	Files            []File `gorm:"foreignKey:ThreadID"`
	UserID           int
	CommunityID      *int // Nullable field for community affiliation
	Content          string
	ScheduledAt      *time.Time
	IsAdvertisement  bool
	ReplyToThreadID  *int
	RepostOfThreadID *int
	RepostText       string
	Categories       []Category `gorm:"many2many:thread_categories;"`
	Hashtags         []Hashtag  `gorm:"many2many:thread_hashtags;"`
	Mentions         []Mention  `gorm:"foreignKey:ThreadID"` // One-to-many with Mention
	ReplyPolicy      ReplyPolicyEnum
	LikeCount        int
	RepostCount      int
	ReplyCount       int
	BookmarkCount    int
	IsPinned         bool
	PollData         Poll   `gorm:"foreignKey:ThreadID"`
	FilesData        []File `gorm:"foreignKey:ThreadID"`
}

type Category struct {
	ID          int        `gorm:"primaryKey"`
	Name        string     `gorm:"type:varchar(255);unique;not null"`
	Description string     `gorm:"type:text"`
	CreatedAt   time.Time  `gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime"`
	DeletedAt   *time.Time `gorm:"index"`
}

type Hashtag struct {
	ID        int        `gorm:"primaryKey"`
	Tag       string     `gorm:"type:varchar(255);unique;not null"` // e.g., "golang"
	Threads   []Thread   `gorm:"many2many:thread_hashtags;"`
	CreatedAt time.Time  `gorm:"autoCreateTime"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime"`
	DeletedAt *time.Time `gorm:"index"`
}

type Mention struct {
	gorm.Model
	ThreadID  int `gorm:"index:idx_thread_user,unique"` // Unique constraint to prevent duplicate mentions
	UserID    int `gorm:"index:idx_thread_user,unique"` // The user being mentioned
	CreatedAt time.Time
}

type Poll struct {
	gorm.Model
	ThreadID int
	Question string
	Options  []PollOption `gorm:"foreignKey:PollID"` // One-to-many relationship with PollOption
}

type PollOption struct {
	gorm.Model
	PollID     int
	OptionText string
	VoteCount  int        // Number of votes for this option (for easy querying)
	Votes      []PollVote `gorm:"foreignKey:PollOptionID"` // One-to-many relationship with PollVote
}

type PollVote struct {
	gorm.Model
	PollID       int `gorm:"index:idx_user_poll,unique"` // Ensure one vote per user per poll
	PollOptionID int
	UserID       int `gorm:"index:idx_user_poll,unique"`
}

type File struct {
	gorm.Model
	ID         uint
	ThreadID   int
	FileURL    string
	FileType   FileTypeEnum `gorm:"type:file_type_enum;not null"`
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
