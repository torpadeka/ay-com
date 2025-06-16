package repository

import (
	"fmt"
	"strconv"

	"github.com/torpadeka/ay-com/communities-service/internal/logger"
	"github.com/torpadeka/ay-com/communities-service/internal/model"
	"gorm.io/gorm"
)

type CommunityRepository struct {
	db     *gorm.DB
	logger *logger.Logger
}

func NewCommunityRepository(db *gorm.DB, logger *logger.Logger) *CommunityRepository {
	return &CommunityRepository{
		db:     db,
		logger: logger,
	}
}

// GetCommunity fetches a community by ID.
func (r *CommunityRepository) GetCommunity(communityID uint) (*model.Community, error) {
	var community model.Community
	if err := r.db.Preload("Categories").First(&community, communityID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, gorm.ErrRecordNotFound
		}
		r.logger.Error("Failed to fetch community: " + err.Error())
		return nil, err
	}
	return &community, nil
}

// ListModerators fetches moderators of a community.
func (r *CommunityRepository) ListModerators(communityID uint) ([]model.CommunityMember, error) {
	var moderators []model.CommunityMember
	if err := r.db.Where("community_id = ? AND role = ?", communityID, model.CommunityRoleModerator).Find(&moderators).Error; err != nil {
		r.logger.Error("Failed to fetch moderators: " + err.Error())
		return nil, err
	}
	return moderators, nil
}

func (r *CommunityRepository) ListCommunities(userID string, communityType string, searchQuery string, categoryIDs []uint, page, pageSize int32) ([]model.Community, int64, error) {
	var communities []model.Community
	var total int64

	offset := (page - 1) * pageSize

	dbQuery := r.db.Model(&model.Community{}).Preload("Categories")

	if searchQuery != "" {
		dbQuery = dbQuery.Where("communities.name ILIKE ? OR communities.description ILIKE ?", "%"+searchQuery+"%", "%"+searchQuery+"%")
		r.logger.Infof("Applying search query: %s", searchQuery)
	}

	r.logger.Debugf("categoryIDs: %v", categoryIDs)

	if len(categoryIDs) > 0 {
		dbQuery = dbQuery.Joins("JOIN community_category_mappings ON community_category_mappings.community_id = communities.id").
			Where("community_category_mappings.community_category_id IN ?", categoryIDs)
		r.logger.Infof("Applying category filter: %v", categoryIDs)
	}

	switch communityType {
	case "PENDING_REQUESTS":
		if userID == "" {
			return nil, 0, fmt.Errorf("user_id is required for PENDING_REQUESTS type")
		}
		userIDInt, err := strconv.Atoi(userID)
		if err != nil {
			return nil, 0, fmt.Errorf("invalid user_id: %w", err)
		}
		dbQuery = dbQuery.Joins("JOIN community_join_requests ON communities.id = community_join_requests.community_id").
			Where("community_join_requests.user_id = ? AND community_join_requests.status = 'PENDING' AND communities.deleted_at IS NULL", userIDInt)
	case "AVAILABLE":
		dbQuery = dbQuery.Where("status = ? AND deleted_at IS NULL", model.CommunityStatusApproved)
	default:
		return nil, 0, gorm.ErrInvalidData
	}

	// Count total items for pagination
	if err := dbQuery.Count(&total).Error; err != nil {
		r.logger.Errorf("Failed to count communities: %v", err)
		return nil, 0, fmt.Errorf("failed to count communities: %w", err)
	}

	r.logger.Debugf("Total communities: %v", total)

	// Fetch communities with pagination
	if err := dbQuery.Offset(int(offset)).Limit(int(pageSize)).Find(&communities).Error; err != nil {
		r.logger.Errorf("Failed to fetch communities: %v", err)
		return nil, 0, fmt.Errorf("failed to fetch communities: %w", err)
	}

	return communities, total, nil
}

func (r *CommunityRepository) ListUnapprovedCommunities(page, pageSize int32) ([]model.Community, int64, error) {
	var communities []model.Community
	var total int64

	offset := (page - 1) * pageSize

	// Count total unapproved communities
	if err := r.db.Model(&model.Community{}).
		Where("status = ? AND deleted_at IS NULL", model.CommunityStatusPending).
		Count(&total).Error; err != nil {
		r.logger.Error("Failed to count unapproved communities: " + err.Error())
		return nil, 0, err
	}

	// Fetch unapproved communities with preloaded categories
	if err := r.db.Preload("Categories").
		Where("status = ? AND deleted_at IS NULL", model.CommunityStatusPending).
		Offset(int(offset)).
		Limit(int(pageSize)).
		Find(&communities).Error; err != nil {
		r.logger.Error("Failed to fetch unapproved communities: " + err.Error())
		return nil, 0, err
	}

	return communities, total, nil
}

func (r *CommunityRepository) ListApprovedCommunities(page, pageSize int32) ([]model.Community, int64, error) {
	var communities []model.Community
	var total int64

	offset := (page - 1) * pageSize

	// Count total approved communities
	if err := r.db.Model(&model.Community{}).
		Where("status = ? AND deleted_at IS NULL", model.CommunityStatusApproved).
		Count(&total).Error; err != nil {
		r.logger.Error("Failed to count approved communities: " + err.Error())
		return nil, 0, err
	}

	// Fetch approved communities with preloaded categories
	if err := r.db.Preload("Categories").
		Where("status = ? AND deleted_at IS NULL", model.CommunityStatusApproved).
		Offset(int(offset)).
		Limit(int(pageSize)).
		Find(&communities).Error; err != nil {
		r.logger.Error("Failed to fetch approved communities: " + err.Error())
		return nil, 0, err
	}

	return communities, total, nil
}

func (r *CommunityRepository) CheckUserStatus(communityID uint, userID int) (isMember bool, isPending bool) {
	var memberCount int64
	if err := r.db.Model(&model.CommunityMember{}).
		Where("community_id = ? AND user_id = ? AND deleted_at IS NULL", communityID, userID).
		Count(&memberCount).Error; err != nil {
		return false, false
	}
	isMember = memberCount > 0

	var pendingCount int64
	if err := r.db.Model(&model.CommunityJoinRequest{}).
		Where("community_id = ? AND user_id = ? AND status = ? AND deleted_at IS NULL", communityID, userID, "PENDING").
		Count(&pendingCount).Error; err != nil {
		return isMember, false
	}
	isPending = pendingCount > 0

	return isMember, isPending
}

func (r *CommunityRepository) ListUserCommunities(userID string, page, pageSize int32, searchQuery string) ([]model.Community, int64, error) {
	var communities []model.Community
	var total int64

	offset := (page - 1) * pageSize

	// Convert userID to int
	userIDInt, err := strconv.Atoi(userID)
	if err != nil {
		r.logger.Error("Invalid user ID: " + err.Error())
		return nil, 0, fmt.Errorf("invalid user ID: %w", err)
	}

	// Build the base query
	query := r.db.Model(&model.Community{}).
		Joins("JOIN community_members cm ON communities.id = cm.community_id").
		Where("cm.user_id = ? AND cm.deleted_at IS NULL AND communities.deleted_at IS NULL AND communities.status = 'APPROVED'", userIDInt)

	// Apply search query if provided
	if searchQuery != "" {
		query = query.Where("communities.name ILIKE ? OR communities.description ILIKE ?", "%"+searchQuery+"%", "%"+searchQuery+"%")
		r.logger.Debugf("Applying search query: %s", searchQuery)
	}

	// Count total communities the user is a member of
	if err := query.Count(&total).Error; err != nil {
		r.logger.Error("Failed to count user communities: " + err.Error())
		return nil, 0, err
	}

	// Fetch communities the user is a member of with preloaded categories
	if err := query.Preload("Categories").
		Offset(int(offset)).
		Limit(int(pageSize)).
		Find(&communities).Error; err != nil {
		r.logger.Error("Failed to fetch user communities: " + err.Error())
		return nil, 0, err
	}

	return communities, total, nil
}

func (r *CommunityRepository) ListPendingJoinCommunities(userID string, page, pageSize int32, searchQuery string) ([]model.Community, int64, error) {
	var communities []model.Community
	var total int64

	offset := (page - 1) * pageSize
	userIDInt, err := strconv.Atoi(userID)
	if err != nil {
		r.logger.Error("Invalid user ID: " + err.Error())
		return nil, 0, fmt.Errorf("invalid user ID: %w", err)
	}

	// Build the base query
	query := r.db.Model(&model.Community{}).
		Joins("JOIN community_join_requests cjr ON communities.id = cjr.community_id").
		Where("cjr.user_id = ? AND cjr.status = ? AND cjr.deleted_at IS NULL AND communities.status = ? AND communities.deleted_at IS NULL",
			userIDInt, "PENDING", model.CommunityStatusApproved)

	// Apply search query if provided
	if searchQuery != "" {
		query = query.Where("communities.name ILIKE ? OR communities.description ILIKE ?", "%"+searchQuery+"%", "%"+searchQuery+"%")
		r.logger.Debugf("Applying search query: %s", searchQuery)
	}

	// Count total communities with pending join requests
	if err := query.Count(&total).Error; err != nil {
		r.logger.Error("Failed to count pending join communities: " + err.Error())
		return nil, 0, err
	}

	// Fetch communities with pending join requests
	if err := query.Preload("Categories").
		Offset(int(offset)).
		Limit(int(pageSize)).
		Find(&communities).Error; err != nil {
		r.logger.Error("Failed to fetch pending join communities: " + err.Error())
		return nil, 0, err
	}

	return communities, total, nil
}

// SearchCommunities searches communities by query and optional category filters.
func (r *CommunityRepository) SearchCommunities(query string, categoryIDs []uint, page, pageSize int32) ([]model.Community, int64, error) {
	var communities []model.Community
	dbQuery := r.db.Model(&model.Community{}).Preload("Categories").
		Where("communities.status = ? AND communities.deleted_at IS NULL", model.CommunityStatusApproved)

	// Apply search query
	if query != "" {
		dbQuery = dbQuery.Where("communities.name ILIKE ? OR communities.description ILIKE ?", "%"+query+"%", "%"+query+"%")
	}

	// Apply category filter
	if len(categoryIDs) > 0 {
		dbQuery = dbQuery.Joins("JOIN community_categories ON community_categories.community_id = communities.id").
			Where("community_categories.community_category_id IN ?", categoryIDs)
	}

	// Count total items for pagination
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		r.logger.Error("Failed to count communities for search: " + err.Error())
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * pageSize
	if err := dbQuery.Offset(int(offset)).Limit(int(pageSize)).Find(&communities).Error; err != nil {
		r.logger.Error("Failed to search communities: " + err.Error())
		return nil, 0, err
	}

	return communities, total, nil
}

func (r *CommunityRepository) CreateCommunity(community *model.Community, categoryIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Create the community
		if err := tx.Create(community).Error; err != nil {
			r.logger.Error("Failed to create community: " + err.Error())
			return err
		}

		// Associate categories
		if len(categoryIDs) > 0 {
			var categories []model.CommunityCategory
			if err := tx.Where("id IN ?", categoryIDs).Find(&categories).Error; err != nil {
				r.logger.Error("Failed to fetch categories: " + err.Error())
				return err
			}
			if err := tx.Model(community).Association("Categories").Append(categories); err != nil {
				r.logger.Error("Failed to associate categories: " + err.Error())
				return err
			}
		}

		// Create the owner membership
		owner := model.CommunityMember{
			CommunityID: community.ID,
			UserID:      community.CreatorID,
			Role:        model.CommunityRoleOwner,
		}
		if err := tx.Create(&owner).Error; err != nil {
			r.logger.Error("Failed to create owner membership: " + err.Error())
			return err
		}

		return nil
	})
}

// ListCommunityMembers fetches members or moderators of a community.
func (r *CommunityRepository) ListCommunityMembers(communityID uint, role string, page, pageSize int32) ([]model.CommunityMember, int64, error) {
	var members []model.CommunityMember
	query := r.db.Model(&model.CommunityMember{}).
		Where("community_id = ? AND deleted_at IS NULL", communityID)

	if role != "" {
		query = query.Where("role = ?", role)
	}

	// Count total items for pagination
	var total int64
	if err := query.Count(&total).Error; err != nil {
		r.logger.Error("Failed to count community members: " + err.Error())
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * pageSize
	if err := query.Offset(int(offset)).Limit(int(pageSize)).Find(&members).Error; err != nil {
		r.logger.Error("Failed to fetch community members: " + err.Error())
		return nil, 0, err
	}

	return members, total, nil
}

// UpdateMemberRole updates the role of a community member.
func (r *CommunityRepository) UpdateMemberRole(communityID uint, userID int, newRole model.CommunityRoleEnum) error {
	var member model.CommunityMember
	if err := r.db.Where("community_id = ? AND user_id = ?", communityID, userID).First(&member).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return gorm.ErrRecordNotFound
		}
		r.logger.Error("Failed to fetch community member: " + err.Error())
		return err
	}

	member.Role = newRole
	if err := r.db.Save(&member).Error; err != nil {
		r.logger.Error("Failed to update member role: " + err.Error())
		return err
	}

	return nil
}

// CreateJoinRequest creates a new join request.
func (r *CommunityRepository) CreateJoinRequest(joinRequest *model.CommunityJoinRequest) error {
	if err := r.db.Create(joinRequest).Error; err != nil {
		r.logger.Error("Failed to create join request: " + err.Error())
		return err
	}
	return nil
}

// DeleteRejectedJoinRequest deletes a rejected join request for a user and community permanently.
func (r *CommunityRepository) DeleteRejectedJoinRequest(communityID uint, userID int) error {
	var joinRequest model.CommunityJoinRequest
	result := r.db.Unscoped().Where("community_id = ? AND user_id = ? AND status = ? AND deleted_at IS NULL", communityID, userID, "REJECTED").Delete(&joinRequest)
	if result.Error != nil {
		r.logger.Errorf("Failed to hard delete rejected join request: %v", result.Error)
		return result.Error
	}
	return nil
}

// ListJoinRequests fetches join requests for a community.
func (r *CommunityRepository) ListJoinRequests(communityID uint, page, pageSize int32) ([]model.CommunityJoinRequest, int64, error) {
	var joinRequests []model.CommunityJoinRequest
	query := r.db.Model(&model.CommunityJoinRequest{}).
		Where("community_id = ? AND deleted_at IS NULL", communityID)

	// Count total items for pagination
	var total int64
	if err := query.Count(&total).Error; err != nil {
		r.logger.Error("Failed to count join requests: " + err.Error())
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * pageSize
	if err := query.Offset(int(offset)).Limit(int(pageSize)).Find(&joinRequests).Error; err != nil {
		r.logger.Error("Failed to fetch join requests: " + err.Error())
		return nil, 0, err
	}

	return joinRequests, total, nil
}

// UpdateJoinRequest updates the status of a join request.
func (r *CommunityRepository) UpdateJoinRequest(joinRequestID uint, status string) (*model.CommunityJoinRequest, error) {
	var joinRequest model.CommunityJoinRequest
	if err := r.db.First(&joinRequest, joinRequestID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, gorm.ErrRecordNotFound
		}
		r.logger.Error("Failed to fetch join request: " + err.Error())
		return nil, err
	}

	joinRequest.Status = status
	if err := r.db.Save(&joinRequest).Error; err != nil {
		r.logger.Error("Failed to update join request: " + err.Error())
		return nil, err
	}

	if status == "APPROVED" {
		// Add the user as a member
		member := model.CommunityMember{
			CommunityID: joinRequest.CommunityID,
			UserID:      joinRequest.UserID,
			Role:        model.CommunityRoleMember,
		}
		if err := r.db.Create(&member).Error; err != nil {
			r.logger.Error("Failed to create community member after join request approval: " + err.Error())
			return nil, err
		}
	}

	return &joinRequest, nil
}

// ListCommunityCategories fetches community categories.
func (r *CommunityRepository) ListCommunityCategories(page, pageSize int32) ([]model.CommunityCategory, int64, error) {
	var categories []model.CommunityCategory
	query := r.db.Model(&model.CommunityCategory{}).Where("deleted_at IS NULL")

	// Count total items for pagination
	var total int64
	if err := query.Count(&total).Error; err != nil {
		r.logger.Error("Failed to count community categories: " + err.Error())
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * pageSize
	if err := query.Offset(int(offset)).Limit(int(pageSize)).Find(&categories).Error; err != nil {
		r.logger.Error("Failed to fetch community categories: " + err.Error())
		return nil, 0, err
	}

	return categories, total, nil
}

// CreateCommunityCategory creates a new community category.
func (r *CommunityRepository) CreateCommunityCategory(category *model.CommunityCategory) error {
	if err := r.db.Create(category).Error; err != nil {
		r.logger.Error("Failed to create community category: " + err.Error())
		return err
	}
	return nil
}

// UpdateCommunityCategory updates an existing community category.
func (r *CommunityRepository) UpdateCommunityCategory(categoryID uint, name, description string) (*model.CommunityCategory, error) {
	var category model.CommunityCategory
	if err := r.db.First(&category, categoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, gorm.ErrRecordNotFound
		}
		r.logger.Error("Failed to fetch community category: " + err.Error())
		return nil, err
	}

	category.Name = name
	category.Description = description
	if err := r.db.Save(&category).Error; err != nil {
		r.logger.Error("Failed to update community category: " + err.Error())
		return nil, err
	}

	return &category, nil
}

// DeleteCommunityCategory deletes a community category.
func (r *CommunityRepository) DeleteCommunityCategory(categoryID uint) error {
	var category model.CommunityCategory
	if err := r.db.First(&category, categoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return gorm.ErrRecordNotFound
		}
		r.logger.Error("Failed to fetch community category for deletion: " + err.Error())
		return err
	}

	if err := r.db.Delete(&category).Error; err != nil {
		r.logger.Error("Failed to delete community category: " + err.Error())
		return err
	}

	return nil
}

// UpdateCommunityStatus updates the status of a community.
func (r *CommunityRepository) UpdateCommunityStatus(communityID uint, status model.CommunityStatusEnum) (*model.Community, error) {
	var community model.Community
	if err := r.db.First(&community, communityID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, gorm.ErrRecordNotFound
		}
		r.logger.Error("Failed to fetch community for status update: " + err.Error())
		return nil, err
	}

	community.Status = status
	if err := r.db.Save(&community).Error; err != nil {
		r.logger.Error("Failed to update community status: " + err.Error())
		return nil, err
	}

	return &community, nil
}

// GetMemberCount returns the number of members in a community.
func (r *CommunityRepository) GetMemberCount(communityID uint) (int64, error) {
	var count int64
	if err := r.db.Model(&model.CommunityMember{}).
		Where("community_id = ? AND deleted_at IS NULL", communityID).
		Count(&count).Error; err != nil {
		r.logger.Error("Failed to count community members: " + err.Error())
		return 0, err
	}
	return count, nil
}
