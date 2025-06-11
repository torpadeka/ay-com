package handler

import (
	"fmt"
	"net/http"
	"slices"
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
	"google.golang.org/protobuf/encoding/protojson"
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
				url, err := cc.supabase.UploadCommunityFile(c.Request.Context(), fileHeader)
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
				url, err := cc.supabase.UploadCommunityFile(c.Request.Context(), fileHeader)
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

func (cc *CommunitiesClient) GetUserCommunitiesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		cc.logger.Infof("Request URL: %s", c.Request.URL.String())
		cc.logger.Infof("Query Params: %v", c.Request.URL.Query())
		userID := c.Query("user_id")

		cc.logger.Infof("Received userID from query: %s", userID)

		communityType := c.Query("type")
		validTypes := []string{"JOINED", "PENDING_REQUESTS", "AVAILABLE", "PENDING", "APPROVED", "PENDING_JOIN"}
		if communityType != "" && !slices.Contains(validTypes, communityType) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type; supported types are JOINED, PENDING_REQUESTS, AVAILABLE, PENDING, APPROVED, PENDING_JOIN"})
			return
		}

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

		// Extract search query
		searchQuery := c.Query("search")

		// Extract and validate category_ids (comma-separated or multiple query params)
		var categoryIDs []string
		// Try c.QueryArray first
		categoryIDsStr := c.QueryArray("category_ids")
		if len(categoryIDsStr) == 0 {
			// Explicitly check for category_ids[] in raw query
			query := c.Request.URL.Query()
			if values, ok := query["category_ids[]"]; ok && len(values) > 0 {
				categoryIDsStr = values
			}
		}
		cc.logger.Infof("Parsed category_ids: %v", categoryIDsStr)
		for _, id := range categoryIDsStr {
			if _, err := strconv.Atoi(id); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid category_id: %s", id)})
				return
			}
			if idInt, _ := strconv.Atoi(id); idInt < 1 {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("category_id must be positive: %s", id)})
				return
			}
			categoryIDs = append(categoryIDs, id)
		}

		req := &proto.ListCommunitiesRequest{
			UserId:      userID,
			Type:        communityType,
			SearchQuery: searchQuery,
			CategoryIds: categoryIDs,
			Pagination: &proto.PaginationRequest{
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

		cc.logger.Infof("Response before marshal: %v", resp)

		// Explicitly marshal the proto message to JSON with EmitUnpopulated
		jsonBytes, err := protojson.MarshalOptions{
			EmitUnpopulated: true, // Include fields with default values
		}.Marshal(resp)
		if err != nil {
			cc.logger.Errorf("Failed to marshal response to JSON: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to serialize response"})
			return
		}

		// Send raw JSON bytes as the response
		c.Data(http.StatusOK, "application/json", jsonBytes)
	}
}

func (cc *CommunitiesClient) GetCommunityHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")
		userID := c.Query("user_id")
		req := &proto.GetCommunityRequest{CommunityId: communityID, UserId: userID}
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

		// Explicitly marshal the proto message to JSON with EmitUnpopulated
		jsonBytes, err := protojson.MarshalOptions{
			EmitUnpopulated: true,
		}.Marshal(resp)
		if err != nil {
			cc.logger.Errorf("Failed to marshal response to JSON: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to serialize response"})
			return
		}

		c.Data(http.StatusOK, "application/json", jsonBytes)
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

func (cc *CommunitiesClient) UpdateMemberRoleHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")
		userID := c.Param("user_id")

		// Parse request body
		var requestBody struct {
			Role string `json:"role"`
		}
		if err := c.ShouldBindJSON(&requestBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		// Validate role
		if _, ok := proto.CommunityRole_value[requestBody.Role]; !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role"})
			return
		}

		req := &proto.UpdateMemberRoleRequest{
			CommunityId: communityID,
			UserId:      userID,
			NewRole:     proto.CommunityRole(proto.CommunityRole_value[requestBody.Role]),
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

func (cc *CommunitiesClient) UpdateJoinRequestHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		joinRequestID := c.Param("request_id")

		// Parse request body
		var requestBody struct {
			Status string `json:"status"`
		}
		if err := c.ShouldBindJSON(&requestBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		// Validate status
		validStatuses := []string{"APPROVED", "REJECTED"}
		if !slices.Contains(validStatuses, requestBody.Status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status; must be APPROVED or REJECTED"})
			return
		}

		req := &proto.UpdateJoinRequestRequest{
			JoinRequestId: joinRequestID,
			Status:        requestBody.Status,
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

func (cc *CommunitiesClient) UpdateCommunityStatusHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		communityID := c.Param("community_id")

		// Parse request body
		var requestBody struct {
			Status string `json:"status"`
		}
		if err := c.ShouldBindJSON(&requestBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		// Validate status
		if _, ok := proto.CommunityStatus_value[requestBody.Status]; !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
			return
		}

		req := &proto.UpdateCommunityStatusRequest{
			CommunityId: communityID,
			Status:      proto.CommunityStatus(proto.CommunityStatus_value[requestBody.Status]),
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
