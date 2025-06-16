package service

import (
	"context"
	"strconv"

	"github.com/torpadeka/ay-com/communities-service/internal/logger"
	"github.com/torpadeka/ay-com/communities-service/internal/model"
	"github.com/torpadeka/ay-com/communities-service/internal/repository"
	"github.com/torpadeka/ay-com/communities-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type CommunitiesService struct {
	proto.UnimplementedCommunitiesServiceServer
	repo   *repository.CommunityRepository
	logger *logger.Logger
}

func NewCommunitiesService(repo *repository.CommunityRepository, logger *logger.Logger, rabbitMQURL, rabbitMQQueue string) (*CommunitiesService, error) {
	// Remove RabbitMQ initialization since notifications are not needed
	return &CommunitiesService{
		repo:   repo,
		logger: logger,
	}, nil
}

func (s *CommunitiesService) GetCommunity(ctx context.Context, req *proto.GetCommunityRequest) (*proto.GetCommunityResponse, error) {
	// Convert community_id from string to uint
	communityID, err := strconv.ParseUint(req.CommunityId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid community ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid community ID: %v", err)
	}

	// Fetch community
	community, err := s.repo.GetCommunity(uint(communityID))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "community not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to fetch community: %v", err)
	}

	// Fetch moderators
	moderators, err := s.repo.ListModerators(uint(communityID))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch moderators: %v", err)
	}

	// Convert to proto
	protoCommunity := convertCommunityToProto(s.repo, community)
	protoModerators := make([]*proto.CommunityMember, len(moderators))
	for i, m := range moderators {
		protoModerators[i] = convertCommunityMemberToProto(&m)
	}

	if req.UserId != "" {
		userIDInt, err := strconv.Atoi(req.UserId)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to convert given user ID: %v", err)
		}

		communityIDInt, err := strconv.Atoi(protoCommunity.Id)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to convert given community ID: %v", err)
		}

		isMember, isPending := s.repo.CheckUserStatus(uint(communityIDInt), userIDInt)
		protoCommunity.UserStatus = &proto.UserStatus{
			IsMember:  isMember,
			IsPending: isPending,
		}
	}

	return &proto.GetCommunityResponse{
		Community:  protoCommunity,
		Moderators: protoModerators,
	}, nil
}

func (s *CommunitiesService) ListCommunities(ctx context.Context, req *proto.ListCommunitiesRequest) (*proto.ListCommunitiesResponse, error) {
	page := req.Pagination.GetPage()
	pageSize := req.Pagination.GetPageSize()
	if page < 1 || pageSize < 1 {
		return nil, status.Error(codes.InvalidArgument, "page and page_size must be positive")
	}

	if pageSize != 25 && pageSize != 30 && pageSize != 35 {
		return nil, status.Error(codes.InvalidArgument, "page_size must be 25, 30, or 35")
	}

	var userID string
	if req.UserId != "" {
		_, err := strconv.Atoi(req.UserId)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid user_id")
		}
		userID = req.UserId
	} else {
		s.logger.Info("userID is empty")
	}

	// Convert category_ids to uint slice
	var categoryIDs []uint
	for _, catID := range req.CategoryIds {
		id, err := strconv.Atoi(catID)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid category_id")
		}
		if id < 1 {
			return nil, status.Error(codes.InvalidArgument, "category_id must be positive")
		}
		categoryIDs = append(categoryIDs, uint(id))
	}

	var communities []model.Community
	var total int64
	var err error

	switch req.Type {
	case "PENDING":
		communities, total, err = s.repo.ListUnapprovedCommunities(page, pageSize)
	case "APPROVED":
		communities, total, err = s.repo.ListApprovedCommunities(page, pageSize)
	case "JOINED":
		if userID == "" {
			return nil, status.Error(codes.InvalidArgument, "user_id is required for JOINED type")
		}
		s.logger.Debugf("Search Query: %v", req.SearchQuery)
		communities, total, err = s.repo.ListUserCommunities(userID, page, pageSize, req.SearchQuery)
	case "PENDING_JOIN":
		if userID == "" {
			return nil, status.Error(codes.InvalidArgument, "user_id is required for PENDING_JOIN type")
		}
		communities, total, err = s.repo.ListPendingJoinCommunities(userID, page, pageSize, req.SearchQuery)
	case "PENDING_REQUESTS", "AVAILABLE":
		communities, total, err = s.repo.ListCommunities(userID, req.Type, req.SearchQuery, categoryIDs, page, pageSize)
	default:
		communities, total, err = s.repo.ListApprovedCommunities(page, pageSize)
	}

	if err != nil {
		if err == gorm.ErrInvalidData {
			return nil, status.Error(codes.InvalidArgument, "invalid type")
		}
		return nil, status.Errorf(codes.Internal, "failed to list communities: %v", err)
	}

	protoCommunities := make([]*proto.Community, len(communities))
	for i, c := range communities {
		protoCommunity := convertCommunityToProto(s.repo, &c)
		if userID != "" {
			userIDInt, err := strconv.Atoi(userID)
			if err != nil {
				continue
			}
			isMember, isPending := s.repo.CheckUserStatus(uint(c.ID), userIDInt)
			protoCommunity.UserStatus = &proto.UserStatus{
				IsMember:  isMember,
				IsPending: isPending,
			}
		}
		protoCommunities[i] = protoCommunity
	}

	totalPages := int32(total / int64(pageSize))
	if total%int64(pageSize) > 0 {
		totalPages++
	}

	s.logger.Debugf("Total pages inside service: %v", totalPages)

	return &proto.ListCommunitiesResponse{
		Communities: protoCommunities,
		Pagination: &proto.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
			TotalItems: total,
		},
	}, nil
}

func (s *CommunitiesService) SearchCommunities(ctx context.Context, req *proto.SearchCommunitiesRequest) (*proto.SearchCommunitiesResponse, error) {
	page := req.Pagination.GetPage()
	pageSize := req.Pagination.GetPageSize()
	if page < 1 || pageSize < 1 {
		return nil, status.Error(codes.InvalidArgument, "page and page_size must be positive")
	}

	// Validate pageSize (25, 30, or 35)
	if pageSize != 25 && pageSize != 30 && pageSize != 35 {
		return nil, status.Error(codes.InvalidArgument, "page_size must be 25, 30, or 35")
	}

	// Convert category_ids from strings to uint
	categoryIDs := make([]uint, len(req.CategoryIds))
	for i, id := range req.CategoryIds {
		uid, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			s.logger.Error("Invalid category ID: " + err.Error())
			return nil, status.Errorf(codes.InvalidArgument, "invalid category ID: %v", err)
		}
		categoryIDs[i] = uint(uid)
	}

	// Search communities
	communities, total, err := s.repo.SearchCommunities(req.Query, categoryIDs, page, pageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to search communities: %v", err)
	}

	// Convert to proto
	protoCommunities := make([]*proto.Community, len(communities))
	for i, c := range communities {
		protoCommunities[i] = convertCommunityToProto(s.repo, &c)
	}

	// Calculate total pages
	totalPages := int32(total / int64(pageSize))
	if total%int64(pageSize) > 0 {
		totalPages++
	}

	return &proto.SearchCommunitiesResponse{
		Communities: protoCommunities,
		Pagination: &proto.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
			TotalItems: total,
		},
	}, nil
}

func (s *CommunitiesService) CreateCommunity(ctx context.Context, req *proto.CreateCommunityRequest) (*proto.CreateCommunityResponse, error) {
	// Validate request
	if req.Name == "" || req.Description == "" || req.CreatorId == "" {
		return nil, status.Error(codes.InvalidArgument, "name, description, and creator_id are required")
	}

	// Convert creator_id to int
	creatorID, err := strconv.Atoi(req.CreatorId)
	if err != nil {
		s.logger.Error("Invalid creator ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid creator ID: %v", err)
	}

	// Convert category_ids to uint
	categoryIDs := make([]uint, len(req.CategoryIds))
	for i, id := range req.CategoryIds {
		uid, err := strconv.ParseUint(id, 10, 32)
		if err != nil {
			s.logger.Error("Invalid category ID: " + err.Error())
			return nil, status.Errorf(codes.InvalidArgument, "invalid category ID: %v", err)
		}
		categoryIDs[i] = uint(uid)
	}

	// Create community model
	community := &model.Community{
		Name:        req.Name,
		Description: req.Description,
		IconURL:     req.IconUrl,
		BannerURL:   req.BannerUrl,
		Rules:       req.Rules,
		CreatorID:   creatorID,
		Status:      model.CommunityStatusPending,
	}

	// Save to database
	if err := s.repo.CreateCommunity(community, categoryIDs); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create community: %v", err)
	}

	// Convert to proto
	return &proto.CreateCommunityResponse{
		Community: convertCommunityToProto(s.repo, community),
	}, nil
}

func (s *CommunitiesService) ListCommunityMembers(ctx context.Context, req *proto.ListCommunityMembersRequest) (*proto.ListCommunityMembersResponse, error) {
	// Convert community_id to uint
	communityID, err := strconv.ParseUint(req.CommunityId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid community ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid community ID: %v", err)
	}

	page := req.Pagination.GetPage()
	pageSize := req.Pagination.GetPageSize()
	if page < 1 || pageSize < 1 {
		return nil, status.Error(codes.InvalidArgument, "page and page_size must be positive")
	}

	// Validate role
	var role model.CommunityRoleEnum
	if req.Role != "" {
		switch req.Role {
		case "MEMBER":
			role = model.CommunityRoleMember
		case "MODERATOR":
			role = model.CommunityRoleModerator
		case "OWNER":
			role = model.CommunityRoleOwner
		default:
			return nil, status.Error(codes.InvalidArgument, "invalid role")
		}
	}

	// Fetch members
	members, total, err := s.repo.ListCommunityMembers(uint(communityID), string(role), page, pageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list community members: %v", err)
	}

	// Convert to proto
	protoMembers := make([]*proto.CommunityMember, len(members))
	for i, m := range members {
		protoMembers[i] = convertCommunityMemberToProto(&m)
	}

	// Calculate total pages
	totalPages := int32(total / int64(pageSize))
	if total%int64(pageSize) > 0 {
		totalPages++
	}

	return &proto.ListCommunityMembersResponse{
		Members: protoMembers,
		Pagination: &proto.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
			TotalItems: total,
		},
	}, nil
}

func (s *CommunitiesService) UpdateMemberRole(ctx context.Context, req *proto.UpdateMemberRoleRequest) (*proto.UpdateMemberRoleResponse, error) {
	// Convert community_id to uint
	communityID, err := strconv.ParseUint(req.CommunityId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid community ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid community ID: %v", err)
	}

	// Convert user_id to int
	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Error("Invalid user ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	// Convert role
	var newRole model.CommunityRoleEnum
	switch req.NewRole {
	case proto.CommunityRole_MODERATOR:
		newRole = model.CommunityRoleModerator
	case proto.CommunityRole_MEMBER:
		newRole = model.CommunityRoleMember
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid new role")
	}

	// Update role
	if err := s.repo.UpdateMemberRole(uint(communityID), userID, newRole); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "member not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to update member role: %v", err)
	}

	return &proto.UpdateMemberRoleResponse{}, nil
}

func (s *CommunitiesService) CreateJoinRequest(ctx context.Context, req *proto.CreateJoinRequestRequest) (*proto.CreateJoinRequestResponse, error) {
	// Convert community_id to uint
	communityID, err := strconv.ParseUint(req.CommunityId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid community ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid community ID: %v", err)
	}

	// Convert user_id to int
	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Error("Invalid user ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	if err := s.repo.DeleteRejectedJoinRequest(uint(communityID), userID); err != nil {
		s.logger.Error("Failed to delete rejected join request: " + err.Error())
		return nil, status.Errorf(codes.Internal, "failed to delete rejected join request: %v", err)
	}

	isMember, isPending := s.repo.CheckUserStatus(uint(communityID), userID)
	if isMember {
		return nil, status.Error(codes.AlreadyExists, "user is already a member")
	}
	if isPending {
		return nil, status.Error(codes.AlreadyExists, "user has a pending join request")
	}

	joinRequest := &model.CommunityJoinRequest{
		CommunityID: uint(communityID),
		UserID:      userID,
		Status:      "PENDING",
	}
	if err := s.repo.CreateJoinRequest(joinRequest); err != nil {
		s.logger.Error("Failed to create join request: " + err.Error())
		return nil, status.Errorf(codes.Internal, "failed to create join request: %v", err)
	}

	// Convert to proto
	return &proto.CreateJoinRequestResponse{
		JoinRequest: convertJoinRequestToProto(joinRequest),
	}, nil
}

func (s *CommunitiesService) ListJoinRequests(ctx context.Context, req *proto.ListJoinRequestsRequest) (*proto.ListJoinRequestsResponse, error) {
	// Convert community_id to uint
	communityID, err := strconv.ParseUint(req.CommunityId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid community ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid community ID: %v", err)
	}

	page := req.Pagination.GetPage()
	pageSize := req.Pagination.GetPageSize()
	if page < 1 || pageSize < 1 {
		return nil, status.Error(codes.InvalidArgument, "page and page_size must be positive")
	}

	// Validate pageSize (25, 30, or 35)
	if pageSize != 25 && pageSize != 30 && pageSize != 35 {
		return nil, status.Error(codes.InvalidArgument, "page_size must be 25, 30, or 35")
	}

	// Fetch join requests
	joinRequests, total, err := s.repo.ListJoinRequests(uint(communityID), page, pageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list join requests: %v", err)
	}

	// Convert to proto
	protoJoinRequests := make([]*proto.CommunityJoinRequest, len(joinRequests))
	for i, jr := range joinRequests {
		protoJoinRequests[i] = convertJoinRequestToProto(&jr)
	}

	// Calculate total pages
	totalPages := int32(total / int64(pageSize))
	if total%int64(pageSize) > 0 {
		totalPages++
	}

	return &proto.ListJoinRequestsResponse{
		JoinRequests: protoJoinRequests,
		Pagination: &proto.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
			TotalItems: total,
		},
	}, nil
}

func (s *CommunitiesService) UpdateJoinRequest(ctx context.Context, req *proto.UpdateJoinRequestRequest) (*proto.UpdateJoinRequestResponse, error) {
	// Convert join_request_id to uint
	joinRequestID, err := strconv.ParseUint(req.JoinRequestId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid join request ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid join request ID: %v", err)
	}

	// Validate status
	if req.Status != "APPROVED" && req.Status != "REJECTED" {
		return nil, status.Error(codes.InvalidArgument, "status must be APPROVED or REJECTED")
	}

	// Update join request
	_, err = s.repo.UpdateJoinRequest(uint(joinRequestID), req.Status)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "join request not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to update join request: %v", err)
	}

	return &proto.UpdateJoinRequestResponse{}, nil
}

func (s *CommunitiesService) ListCommunityCategories(ctx context.Context, req *proto.ListCommunityCategoriesRequest) (*proto.ListCommunityCategoriesResponse, error) {
	page := req.Pagination.GetPage()
	pageSize := req.Pagination.GetPageSize()
	if page < 1 || pageSize < 1 {
		return nil, status.Error(codes.InvalidArgument, "page and page_size must be positive")
	}

	// Validate pageSize (25, 30, or 35)
	if pageSize != 25 && pageSize != 30 && pageSize != 35 {
		return nil, status.Error(codes.InvalidArgument, "page_size must be 25, 30, or 35")
	}

	// Fetch categories
	categories, total, err := s.repo.ListCommunityCategories(page, pageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list community categories: %v", err)
	}

	// Convert to proto
	protoCategories := make([]*proto.CommunityCategory, len(categories))
	for i, c := range categories {
		protoCategories[i] = convertCommunityCategoryToProto(&c)
	}

	// Calculate total pages
	totalPages := int32(total / int64(pageSize))
	if total%int64(pageSize) > 0 {
		totalPages++
	}

	return &proto.ListCommunityCategoriesResponse{
		Categories: protoCategories,
		Pagination: &proto.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
			TotalItems: total,
		},
	}, nil
}

func (s *CommunitiesService) CreateCommunityCategory(ctx context.Context, req *proto.CreateCommunityCategoryRequest) (*proto.CreateCommunityCategoryResponse, error) {
	// Validate request
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	// Create category
	category := &model.CommunityCategory{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.repo.CreateCommunityCategory(category); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create community category: %v", err)
	}

	// Convert to proto
	return &proto.CreateCommunityCategoryResponse{
		Category: convertCommunityCategoryToProto(category),
	}, nil
}

func (s *CommunitiesService) UpdateCommunityCategory(ctx context.Context, req *proto.UpdateCommunityCategoryRequest) (*proto.UpdateCommunityCategoryResponse, error) {
	// Convert category_id to uint
	categoryID, err := strconv.ParseUint(req.CategoryId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid category ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid category ID: %v", err)
	}

	// Update category
	category, err := s.repo.UpdateCommunityCategory(uint(categoryID), req.Name, req.Description)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "category not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to update community category: %v", err)
	}

	// Convert to proto
	return &proto.UpdateCommunityCategoryResponse{
		Category: convertCommunityCategoryToProto(category),
	}, nil
}

func (s *CommunitiesService) DeleteCommunityCategory(ctx context.Context, req *proto.DeleteCommunityCategoryRequest) (*proto.DeleteCommunityCategoryResponse, error) {
	// Convert category_id to uint
	categoryID, err := strconv.ParseUint(req.CategoryId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid category ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid category ID: %v", err)
	}

	// Delete category
	if err := s.repo.DeleteCommunityCategory(uint(categoryID)); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "category not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to delete community category: %v", err)
	}

	return &proto.DeleteCommunityCategoryResponse{}, nil
}

func (s *CommunitiesService) UpdateCommunityStatus(ctx context.Context, req *proto.UpdateCommunityStatusRequest) (*proto.UpdateCommunityStatusResponse, error) {
	// Convert community_id to uint
	communityID, err := strconv.ParseUint(req.CommunityId, 10, 32)
	if err != nil {
		s.logger.Error("Invalid community ID: " + err.Error())
		return nil, status.Errorf(codes.InvalidArgument, "invalid community ID: %v", err)
	}

	// Convert status
	var communityStatus model.CommunityStatusEnum
	switch req.Status {
	case proto.CommunityStatus_APPROVED:
		communityStatus = model.CommunityStatusApproved
	case proto.CommunityStatus_REJECTED:
		communityStatus = model.CommunityStatusRejected
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid status") // Fixed syntax
	}

	// Update status
	_, err = s.repo.UpdateCommunityStatus(uint(communityID), communityStatus)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "community not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to update community status: %v", err)
	}

	return &proto.UpdateCommunityStatusResponse{}, nil
}

// Helper functions to convert model structs to proto messages

func convertCommunityToProto(repo *repository.CommunityRepository, c *model.Community) *proto.Community {
	memberCount, _ := repo.GetMemberCount(c.ID)
	return &proto.Community{
		Id:          strconv.FormatUint(uint64(c.ID), 10),
		Name:        c.Name,
		Description: c.Description,
		IconUrl:     c.IconURL,
		BannerUrl:   c.BannerURL,
		Rules:       c.Rules,
		CreatorId:   strconv.Itoa(c.CreatorID),
		CreatedAt:   timestamppb.New(c.CreatedAt),
		Status:      convertCommunityStatusToProto(c.Status),
		Categories:  convertCategoriesToProto(c.Categories),
		MemberCount: int32(memberCount),
	}
}

func convertCommunityStatusToProto(status model.CommunityStatusEnum) proto.CommunityStatus {
	switch status {
	case model.CommunityStatusPending:
		return proto.CommunityStatus_PENDING
	case model.CommunityStatusApproved:
		return proto.CommunityStatus_APPROVED
	case model.CommunityStatusRejected:
		return proto.CommunityStatus_REJECTED
	default:
		return proto.CommunityStatus_PENDING // Default to PENDING if unknown
	}
}

func convertCategoriesToProto(categories []model.CommunityCategory) []*proto.CommunityCategory {
	protoCategories := make([]*proto.CommunityCategory, len(categories))
	for i, c := range categories {
		protoCategories[i] = convertCommunityCategoryToProto(&c)
	}
	return protoCategories
}

func convertCommunityCategoryToProto(c *model.CommunityCategory) *proto.CommunityCategory {
	return &proto.CommunityCategory{
		Id:          strconv.FormatUint(uint64(c.ID), 10),
		Name:        c.Name,
		Description: c.Description,
	}
}

func convertCommunityMemberToProto(m *model.CommunityMember) *proto.CommunityMember {
	return &proto.CommunityMember{
		UserId:   strconv.Itoa(m.UserID),
		Role:     convertCommunityRoleToProto(m.Role),
		JoinedAt: timestamppb.New(m.JoinedAt),
	}
}

func convertCommunityRoleToProto(role model.CommunityRoleEnum) proto.CommunityRole {
	switch role {
	case model.CommunityRoleOwner:
		return proto.CommunityRole_OWNER
	case model.CommunityRoleModerator:
		return proto.CommunityRole_MODERATOR
	case model.CommunityRoleMember:
		return proto.CommunityRole_MEMBER
	default:
		return proto.CommunityRole_MEMBER
	}
}

func convertJoinRequestToProto(jr *model.CommunityJoinRequest) *proto.CommunityJoinRequest {
	return &proto.CommunityJoinRequest{
		Id:          strconv.FormatUint(uint64(jr.ID), 10),
		CommunityId: strconv.FormatUint(uint64(jr.CommunityID), 10),
		UserId:      strconv.Itoa(jr.UserID),
		RequestedAt: timestamppb.New(jr.RequestedAt),
		Status:      jr.Status,
	}
}
