package model

import (
	"time"

	"gorm.io/gorm"
)

// CommunityStatusEnum defines the possible approval states for a community.
type CommunityStatusEnum string

const (
	CommunityStatusPending  CommunityStatusEnum = "PENDING"
	CommunityStatusApproved CommunityStatusEnum = "APPROVED"
	CommunityStatusRejected CommunityStatusEnum = "REJECTED"
)

// CommunityRoleEnum defines the possible roles a user can have in a community.
type CommunityRoleEnum string

const (
	CommunityRoleOwner     CommunityRoleEnum = "OWNER"
	CommunityRoleModerator CommunityRoleEnum = "MODERATOR"
	CommunityRoleMember    CommunityRoleEnum = "MEMBER"
)

// Community represents a community entity.
type Community struct {
	gorm.Model
	ID          uint                `gorm:"primaryKey"`
	Name        string              `gorm:"type:varchar(255);not null;unique"`
	Description string              `gorm:"type:text;not null"`
	IconURL     string              `gorm:"type:varchar(255)"` // URL to the community's icon (stored in Supabase)
	BannerURL   string              `gorm:"type:varchar(255)"` // URL to the community's banner (stored in Supabase)
	Rules       string              `gorm:"type:text"`         // Community rules
	CreatorID   int                 `gorm:"not null"`          // UserID of the creator (references Users microservice)
	CreatedAt   time.Time           `gorm:"autoCreateTime"`
	UpdatedAt   time.Time           `gorm:"autoUpdateTime"`
	DeletedAt   *time.Time          `gorm:"index"`
	Status      CommunityStatusEnum `gorm:"type:community_status_enum;default:'PENDING';not null"` // Pending until admin approval
	Categories  []CommunityCategory `gorm:"many2many:community_category_mappings;"`                // Many-to-many with categories via a new join table name
}

// CommunityMember represents a user's membership in a community.
type CommunityMember struct {
	gorm.Model
	CommunityID uint              `gorm:"index:idx_community_user,unique"` // References Community.ID
	UserID      int               `gorm:"index:idx_community_user,unique"` // References Users microservice (UserID only)
	Role        CommunityRoleEnum `gorm:"type:community_role_enum;not null;default:'MEMBER'"`
	JoinedAt    time.Time         `gorm:"autoCreateTime"`
}

// CommunityJoinRequest represents a user's request to join a community.
type CommunityJoinRequest struct {
	gorm.Model
	CommunityID uint       `gorm:"index:idx_community_user_request,unique"` // References Community.ID
	UserID      int        `gorm:"index:idx_community_user_request,unique"` // References Users microservice (UserID only)
	RequestedAt time.Time  `gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime"`
	DeletedAt   *time.Time `gorm:"index"`
	Status      string     `gorm:"type:varchar(20);default:'PENDING';not null"` // PENDING, APPROVED, REJECTED
}

// CommunityCategory represents a category for communities (e.g., gaming, sports).
type CommunityCategory struct {
	gorm.Model
	ID          uint       `gorm:"primaryKey"`
	Name        string     `gorm:"type:varchar(255);unique;not null"`
	Description string     `gorm:"type:text"`
	CreatedAt   time.Time  `gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime"`
	DeletedAt   *time.Time `gorm:"index"`
}

// CommunityCategoryMapping represents the join table for the many-to-many relationship.
type CommunityCategoryMapping struct {
	CommunityID         uint `gorm:"primaryKey;column:community_id"`          // Foreign key to Community
	CommunityCategoryID uint `gorm:"primaryKey;column:community_category_id"` // Foreign key to CommunityCategory
}
