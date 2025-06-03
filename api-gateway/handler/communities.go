package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"github.com/torpadeka/ay-com/api-gateway/storage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status" // Corrected import for status
)

// CommunitiesClient manages community-related operations and integrates with Supabase for media storage.
type CommunitiesClient struct {
	client   proto.CommunitiesServiceClient
	logger   model.Logger
	supabase *storage.SupabaseStorage
	config   model.Config
}

// NewCommunitiesClient initializes a new CommunitiesClient with gRPC connection and Supabase storage.
func NewCommunitiesClient(communitiesServiceAddr string, logger model.Logger, config model.Config) (*CommunitiesClient, error) {
	conn, err := grpc.NewClient(communitiesServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Communities service: %v", err)
	}

	supabase, err := storage.NewSupabaseStorage(config.SupabaseUrl, config.SupabaseKey, "ay-com")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Supabase storage: %v", err)
	}

	return &CommunitiesClient{
		client:   proto.NewCommunitiesServiceClient(conn),
		logger:   logger,
		supabase: supabase,
		config:   config,
	}, nil
}

// CreateCommunityHandler handles the creation of a new community using form data.
func (cc *CommunitiesClient) CreateCommunityHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse multipart form data (50MB limit)
		if err := c.Request.ParseMultipartForm(50 << 20); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		name := c.Request.FormValue("name")
		description := c.Request.FormValue("description")
		creatorID := c.Request.FormValue("creator_id")
		rules := c.Request.FormValue("rules")
		categoryIDsStr := c.Request.FormValue("category_ids")

		// Validate required fields
		if name == "" || description == "" || creatorID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name, description, and creator_id are required"})
			return
		}

		// Convert creatorID to int
		_, err := strconv.Atoi(creatorID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid creator_id"})
			return
		}

		// Handle icon upload
		var iconURL string
		if files := c.Request.MultipartForm.File["icon"]; len(files) > 0 {
			for _, fileHeader := range files {
				if fileHeader.Size > 50*1024*1024 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Icon file must be under 50MB"})
					return
				}
				url, err := cc.supabase.UploadThreadFile(c.Request.Context(), fileHeader) // Reuse UploadThreadFile
				if err != nil {
					cc.logger.Errorf("Failed to upload icon to Supabase: %v", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload icon"})
					return
				}
				iconURL = url // Assuming single icon for simplicity
			}
		}

		// Handle banner upload
		var bannerURL string
		if files := c.Request.MultipartForm.File["banner"]; len(files) > 0 {
			for _, fileHeader := range files {
				if fileHeader.Size > 50*1024*1024 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Banner file must be under 50MB"})
					return
				}
				url, err := cc.supabase.UploadThreadFile(c.Request.Context(), fileHeader) // Reuse UploadThreadFile
				if err != nil {
					cc.logger.Errorf("Failed to upload banner to Supabase: %v", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner"})
					return
				}
				bannerURL = url // Assuming single banner for simplicity
			}
		}

		// Parse category IDs
		var categoryIDs []string
		if categoryIDsStr != "" {
			for _, idStr := range strings.Split(categoryIDsStr, ",") {
				id := strings.TrimSpace(idStr)
				if id != "" {
					_, err := strconv.ParseUint(id, 10, 32)
					if err != nil {
						c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
						return
					}
					categoryIDs = append(categoryIDs, id)
				}
			}
		}

		// Prepare gRPC request
		req := &proto.CreateCommunityRequest{
			Name:        name,
			Description: description,
			IconUrl:     iconURL,
			BannerUrl:   bannerURL,
			Rules:       rules,
			CreatorId:   creatorID,
			CategoryIds: categoryIDs,
		}

		resp, err := cc.client.CreateCommunity(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// GetUserCommunitiesHandler lists communities for a user (maps to ListCommunities).
func (cc *CommunitiesClient) GetUserCommunitiesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get query parameters
		userID := c.Query("user_id")
		communityType := c.Query("type")
		page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
		if err != nil || page < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
			return
		}
		pageSize, err := strconv.ParseInt(c.DefaultQuery("page_size", "25"), 10, 32)
		if err != nil || pageSize < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page_size"})
			return
		}
		if pageSize != 25 && pageSize != 30 && pageSize != 35 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be 25, 30, or 35"})
			return
		}

		// Prepare gRPC request
		req := &proto.ListCommunitiesRequest{
			UserId: userID,
			Type:   communityType,
			Pagination: &proto.PaginationRequest{ // Corrected to proto.Pagination
				Page:     int32(page),
				PageSize: int32(pageSize),
			},
		}

		resp, err := cc.client.ListCommunities(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// GetCommunityHandler retrieves a specific community.
func (cc *CommunitiesClient) GetCommunityHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")
		req := &proto.GetCommunityRequest{CommunityId: communityID}
		resp, err := cc.client.GetCommunity(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// SearchCommunitiesHandler searches communities based on query and categories.
func (cc *CommunitiesClient) SearchCommunitiesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Query("query")
		categoryIDsStr := c.QueryArray("category_ids")
		page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
		if err != nil || page < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
			return
		}
		pageSize, err := strconv.ParseInt(c.DefaultQuery("page_size", "25"), 10, 32)
		if err != nil || pageSize < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page_size"})
			return
		}
		if pageSize != 25 && pageSize != 30 && pageSize != 35 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be 25, 30, or 35"})
			return
		}

		req := &proto.SearchCommunitiesRequest{
			Query:       query,
			CategoryIds: categoryIDsStr,
			Pagination: &proto.PaginationRequest{ // Corrected to proto.Pagination
				Page:     int32(page),
				PageSize: int32(pageSize),
			},
		}
		resp, err := cc.client.SearchCommunities(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// ListCommunityMembersHandler lists members of a community.
func (cc *CommunitiesClient) ListCommunityMembersHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")
		role := c.Query("role")
		page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
		if err != nil || page < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
			return
		}
		pageSize, err := strconv.ParseInt(c.DefaultQuery("page_size", "25"), 10, 32)
		if err != nil || pageSize < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page_size"})
			return
		}
		if pageSize != 25 && pageSize != 30 && pageSize != 35 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be 25, 30, or 35"})
			return
		}

		req := &proto.ListCommunityMembersRequest{
			CommunityId: communityID,
			Role:        role,
			Pagination: &proto.PaginationRequest{ // Corrected to proto.Pagination
				Page:     int32(page),
				PageSize: int32(pageSize),
			},
		}
		resp, err := cc.client.ListCommunityMembers(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// UpdateMemberRoleHandler updates the role of a community member.
func (cc *CommunitiesClient) UpdateMemberRoleHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")
		userID := c.Param("user_id")
		newRole := c.Query("role")

		req := &proto.UpdateMemberRoleRequest{
			CommunityId: communityID,
			UserId:      userID,
			NewRole:     proto.CommunityRole(proto.CommunityRole_value[newRole]),
		}
		resp, err := cc.client.UpdateMemberRole(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// CreateJoinRequestHandler creates a new join request for a community.
func (cc *CommunitiesClient) CreateJoinRequestHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")
		userID := c.Param("user_id")

		req := &proto.CreateJoinRequestRequest{
			CommunityId: communityID,
			UserId:      userID,
		}
		resp, err := cc.client.CreateJoinRequest(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// ListJoinRequestsHandler lists join requests for a community.
func (cc *CommunitiesClient) ListJoinRequestsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")
		page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
		if err != nil || page < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
			return
		}
		pageSize, err := strconv.ParseInt(c.DefaultQuery("page_size", "25"), 10, 32)
		if err != nil || pageSize < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page_size"})
			return
		}
		if pageSize != 25 && pageSize != 30 && pageSize != 35 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be 25, 30, or 35"})
			return
		}

		req := &proto.ListJoinRequestsRequest{
			CommunityId: communityID,
			Pagination: &proto.PaginationRequest{ // Corrected to proto.Pagination
				Page:     int32(page),
				PageSize: int32(pageSize),
			},
		}
		resp, err := cc.client.ListJoinRequests(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// UpdateJoinRequestHandler updates the status of a join request.
func (cc *CommunitiesClient) UpdateJoinRequestHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		joinRequestID := c.Param("request_id")
		reqStatus := c.Query("status")

		req := &proto.UpdateJoinRequestRequest{
			JoinRequestId: joinRequestID,
			Status:        reqStatus,
		}
		resp, err := cc.client.UpdateJoinRequest(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// ListCommunityCategoriesHandler lists all community categories.
func (cc *CommunitiesClient) ListCommunityCategoriesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
		if err != nil || page < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
			return
		}
		pageSize, err := strconv.ParseInt(c.DefaultQuery("page_size", "25"), 10, 32)
		if err != nil || pageSize < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page_size"})
			return
		}
		if pageSize != 25 && pageSize != 30 && pageSize != 35 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be 25, 30, or 35"})
			return
		}

		req := &proto.ListCommunityCategoriesRequest{
			Pagination: &proto.PaginationRequest{ // Corrected to proto.Pagination
				Page:     int32(page),
				PageSize: int32(pageSize),
			},
		}
		resp, err := cc.client.ListCommunityCategories(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// CreateCommunityCategoryHandler creates a new community category.
func (cc *CommunitiesClient) CreateCommunityCategoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.CreateCommunityCategoryRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		resp, err := cc.client.CreateCommunityCategory(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// UpdateCommunityCategoryHandler updates an existing community category.
func (cc *CommunitiesClient) UpdateCommunityCategoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		categoryID := c.Param("id")
		var req proto.UpdateCommunityCategoryRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}
		req.CategoryId = categoryID

		resp, err := cc.client.UpdateCommunityCategory(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// DeleteCommunityCategoryHandler deletes a community category.
func (cc *CommunitiesClient) DeleteCommunityCategoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		categoryID := c.Param("id")
		req := &proto.DeleteCommunityCategoryRequest{CategoryId: categoryID}

		resp, err := cc.client.DeleteCommunityCategory(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}

// UpdateCommunityStatusHandler updates the status of a community.
func (cc *CommunitiesClient) UpdateCommunityStatusHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")
		reqStatus := c.Query("status")

		req := &proto.UpdateCommunityStatusRequest{
			CommunityId: communityID,
			Status:      proto.CommunityStatus(proto.CommunityStatus_value[reqStatus]),
		}
		resp, err := cc.client.UpdateCommunityStatus(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, resp)
	}
}
