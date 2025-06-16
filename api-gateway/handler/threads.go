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
	"google.golang.org/grpc/status"
)

// ThreadsClient manages thread-related operations and integrates with Supabase for media storage.
type ThreadsClient struct {
	client   proto.ThreadServiceClient
	logger   model.Logger
	supabase *storage.SupabaseStorage
	config   model.Config
}

// NewThreadsClient initializes a new ThreadsClient with gRPC connection and Supabase storage.
func NewThreadsClient(threadsServiceAddr string, logger model.Logger, config model.Config) (*ThreadsClient, error) {
	conn, err := grpc.NewClient(threadsServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Threads service: %v", err)
	}

	supabase, err := storage.NewSupabaseStorage(config.SupabaseUrl, config.SupabaseKey, "ay-com")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Supabase storage: %v", err)
	}

	return &ThreadsClient{
		client:   proto.NewThreadServiceClient(conn),
		logger:   logger,
		supabase: supabase,
		config:   config,
	}, nil
}

// @Summary      Create a new thread
// @Description  Creates a new thread with optional media attachments, categories, poll, and scheduling.
// @Tags         Threads
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id          formData  string  true  "User ID"
// @Param        content          formData  string  true  "Thread content"
// @Param        media            formData  file    false  "Media files (jpg, png, jpeg, mp4, etc., max 50MB each)"
// @Param        community_id     formData  string  false  "Community ID (optional)"
// @Param        reply_policy     formData  string  false  "Reply policy (e.g., EVERYONE, ACCOUNTS_YOU_FOLLOW, VERIFIED_ACCOUNTS)"
// @Param        scheduled_at     formData  string  false  "Scheduled time (RFC3339 format, e.g., 2025-05-08T10:00:00Z)"
// @Param        category_ids     formData  string  false  "Comma-separated category IDs"
// @Param        poll_question    formData  string  false  "Poll question"
// @Param        poll_options     formData  string  false  "Comma-separated poll options (at least 2 options required if poll_question is provided)"
// @Param        hashtags         formData  string  false  "Comma-separated hashtags"
// @Param        mentions         formData  string  false  "Comma-separated user IDs for mentions"
// @Success      200  {object}  proto.CreateThreadResponse  "Thread created successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or content"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads [post]
func (tc *ThreadsClient) CreateThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(50 << 20); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		userID := c.Request.FormValue("user_id")
		content := c.Request.FormValue("content")
		communityID := c.Request.FormValue("community_id")
		replyPolicy := c.Request.FormValue("reply_policy")
		scheduledAt := c.Request.FormValue("scheduled_at")
		categoryIDsStr := c.Request.FormValue("category_ids")
		pollQuestion := c.Request.FormValue("poll_question")
		pollOptionsStr := c.Request.FormValue("poll_options")
		hashtagsStr := c.Request.FormValue("hashtags")
		mentionsStr := c.Request.FormValue("mentions")

		if userID == "" || content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and content are required"})
			return
		}

		// Handle media uploads
		fileURLs := make([]string, 0)
		if files := c.Request.MultipartForm.File["media"]; len(files) > 0 {
			for _, fileHeader := range files {
				if fileHeader.Size > 50*1024*1024 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Media file must be under 50MB"})
					return
				}

				url, err := tc.supabase.UploadThreadFile(c.Request.Context(), fileHeader)
				if err != nil {
					tc.logger.Errorf("Failed to upload file to Supabase: %v", err)
					continue
				}
				fileURLs = append(fileURLs, url)
			}
		}

		// Parse category IDs
		var categoryIDs []int32
		if categoryIDsStr != "" {
			for _, idStr := range strings.Split(categoryIDsStr, ",") {
				id, err := strconv.Atoi(strings.TrimSpace(idStr))
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
					return
				}
				categoryIDs = append(categoryIDs, int32(id))
			}
		}

		// Parse and validate poll options
		var poll *proto.Poll
		if pollQuestion != "" {
			if pollOptionsStr == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "poll_options are required when poll_question is provided"})
				return
			}

			var options []string
			for _, opt := range strings.Split(pollOptionsStr, ",") {
				trimmedOpt := strings.TrimSpace(opt)
				if trimmedOpt != "" {
					options = append(options, trimmedOpt)
				}
			}

			if len(options) < 2 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "At least 2 poll options are required"})
				return
			}

			pollOptions := make([]*proto.PollOption, len(options))
			for i, opt := range options {
				pollOptions[i] = &proto.PollOption{Text: opt}
			}

			poll = &proto.Poll{
				Question: pollQuestion,
				Options:  pollOptions,
			}
		} else if pollOptionsStr != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "poll_question is required when poll_options are provided"})
			return
		}

		// Parse hashtags
		var hashtags []string
		if hashtagsStr != "" {
			for _, hashtag := range strings.Split(hashtagsStr, ",") {
				hashtag = strings.TrimSpace(hashtag)
				if hashtag != "" {
					hashtags = append(hashtags, hashtag)
				}
			}
		}

		// Parse mentions
		var mentions []string
		if mentionsStr != "" {
			for _, mention := range strings.Split(mentionsStr, ",") {
				mention = strings.TrimSpace(mention)
				if mention != "" {
					mentions = append(mentions, mention)
				}
			}
		}

		// Parse reply policy
		var replyPolicyEnum proto.ReplyPolicy
		if replyPolicy != "" {
			switch replyPolicy {
			case "EVERYONE":
				replyPolicyEnum = proto.ReplyPolicy_EVERYONE
			case "ACCOUNTS_YOU_FOLLOW":
				replyPolicyEnum = proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW
			case "VERIFIED_ACCOUNTS":
				replyPolicyEnum = proto.ReplyPolicy_VERIFIED_ACCOUNTS
			case "ONLY_MENTIONED":
				replyPolicyEnum = proto.ReplyPolicy_ONLY_MENTIONED
			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reply policy"})
				return
			}
		}

		// Parse scheduled_at
		var scheduledAtPtr *string
		if scheduledAt != "" {
			scheduledAtPtr = &scheduledAt
		}

		req := &proto.CreateThreadRequest{
			UserId:      userID,
			Content:     content,
			FileUrls:    fileURLs,
			CommunityId: communityID,
			ReplyPolicy: replyPolicyEnum,
			ScheduledAt: scheduledAtPtr,
			CategoryIds: categoryIDs,
			Poll:        poll,
			Hashtags:    hashtags,
			Mentions:    mentions,
		}

		resp, err := tc.client.CreateThread(c.Request.Context(), req)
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

// @Summary      Create a reply to a thread
// @Description  Creates a reply to a thread with optional media attachments.
// @Tags         Threads
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id          formData  string  true  "User ID"
// @Param        parent_thread_id formData  string  true  "Parent thread ID"
// @Param        content          formData  string  true  "Reply content"
// @Param        media            formData  file    false  "Media files (jpg, png, jpeg, mp4, etc., max 50MB each)"
// @Param        community_id     formData  string  false  "Community ID (optional, inherited from parent if not specified)"
// @Param        reply_policy     formData  string  false  "Reply policy (e.g., EVERYONE, ACCOUNTS_YOU_FOLLOW, VERIFIED_ACCOUNTS)"
// @Param        category_ids     formData  string  false  "Comma-separated category IDs"
// @Param        poll_question    formData  string  false  "Poll question"
// @Param        poll_options     formData  string  false  "Comma-separated poll options (at least 2 options required if poll_question is provided)"
// @Param        hashtags         formData  string  false  "Comma-separated hashtags"
// @Param        mentions         formData  string  false  "Comma-separated user IDs for mentions"
// @Success      200  {object}  proto.CreateReplyResponse  "Reply created successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id, parent_thread_id, or content"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{parent_thread_id}/replies [post]
func (tc *ThreadsClient) CreateReplyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(50 << 20); err != nil {
			tc.logger.Errorf("Failed to parse multipart form: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Failed to parse form: %s", err.Error())})
			return
		}

		userID := c.Request.FormValue("user_id")
		parentThreadID := c.Request.FormValue("parent_thread_id")
		content := c.Request.FormValue("content")
		communityID := c.Request.FormValue("community_id")
		replyPolicy := c.Request.FormValue("reply_policy")
		categoryIDsStr := c.Request.FormValue("category_ids")
		hashtagsStr := c.Request.FormValue("hashtags")
		mentionsStr := c.Request.FormValue("mentions")

		if userID == "" || parentThreadID == "" || content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id, parent_thread_id, and content are required"})
			tc.logger.Errorf("Failed to parse multipart form: %v", "Data missing")
			return
		}

		tc.logger.Debug("Parsed 1st part of creating reply")

		// Handle media uploads
		fileURLs := make([]string, 0)
		if files := c.Request.MultipartForm.File["media"]; len(files) > 0 {
			for _, fileHeader := range files {
				if fileHeader.Size > 50*1024*1024 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Media file must be under 50MB"})
					return
				}

				url, err := tc.supabase.UploadThreadFile(c.Request.Context(), fileHeader)
				if err != nil {
					tc.logger.Errorf("Failed to upload file to Supabase: %v", err)
					continue
				}
				fileURLs = append(fileURLs, url)
			}
		}

		// Parse category IDs
		var categoryIDs []int32
		if categoryIDsStr != "" {
			for _, idStr := range strings.Split(categoryIDsStr, ",") {
				id, err := strconv.Atoi(strings.TrimSpace(idStr))
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
					return
				}
				categoryIDs = append(categoryIDs, int32(id))
			}
		}

		// Parse hashtags
		var hashtags []string
		if hashtagsStr != "" {
			for _, hashtag := range strings.Split(hashtagsStr, ",") {
				hashtag = strings.TrimSpace(hashtag)
				if hashtag != "" {
					hashtags = append(hashtags, hashtag)
				}
			}
		}

		// Parse mentions
		var mentions []string
		if mentionsStr != "" {
			for _, mention := range strings.Split(mentionsStr, ",") {
				mention = strings.TrimSpace(mention)
				if mention != "" {
					mentions = append(mentions, mention)
				}
			}
		}

		// Parse reply policy
		var replyPolicyEnum proto.ReplyPolicy
		if replyPolicy != "" {
			switch replyPolicy {
			case "EVERYONE":
				replyPolicyEnum = proto.ReplyPolicy_EVERYONE
			case "ACCOUNTS_YOU_FOLLOW":
				replyPolicyEnum = proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW
			case "VERIFIED_ACCOUNTS":
				replyPolicyEnum = proto.ReplyPolicy_VERIFIED_ACCOUNTS
			case "ONLY_MENTIONED":
				replyPolicyEnum = proto.ReplyPolicy_ONLY_MENTIONED
			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reply policy"})
				return
			}
		}

		req := &proto.CreateReplyRequest{
			UserId:         userID,
			ParentThreadId: parentThreadID,
			Content:        content,
			FileUrls:       fileURLs,
			CommunityId:    communityID,
			ReplyPolicy:    replyPolicyEnum,
			CategoryIds:    categoryIDs,
			Hashtags:       hashtags,
			Mentions:       mentions,
		}

		resp, err := tc.client.CreateReply(c.Request.Context(), req)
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

// @Summary      Create a repost of a thread
// @Description  Creates a repost of an existing thread with optional repost text.
// @Tags         Threads
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id          formData  string  true  "User ID"
// @Param        original_thread_id formData  string  true  "Original thread ID"
// @Param        repost_text      formData  string  false  "Optional repost text"
// @Param        media            formData  file    false  "Media files (jpg, png, jpeg, mp4, etc., max 50MB each)"
// @Param        community_id     formData  string  false  "Community ID (optional, inherited from original if not specified)"
// @Param        reply_policy     formData  string  false  "Reply policy (e.g., EVERYONE, ACCOUNTS_YOU_FOLLOW, VERIFIED_ACCOUNTS)"
// @Param        category_ids     formData  string  false  "Comma-separated category IDs"
// @Param        hashtags         formData  string  false  "Comma-separated hashtags"
// @Param        mentions         formData  string  false  "Comma-separated user IDs for mentions"
// @Success      200  {object}  proto.CreateRepostResponse  "Repost created successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or original_thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/repost [post]
func (tc *ThreadsClient) CreateRepostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(50 << 20); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		userID := c.Request.FormValue("user_id")
		originalThreadID := c.Request.FormValue("original_thread_id")
		repostText := c.Request.FormValue("repost_text")
		communityID := c.Request.FormValue("community_id")
		replyPolicy := c.Request.FormValue("reply_policy")
		categoryIDsStr := c.Request.FormValue("category_ids")
		hashtagsStr := c.Request.FormValue("hashtags")
		mentionsStr := c.Request.FormValue("mentions")

		if userID == "" || originalThreadID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and original_thread_id are required"})
			return
		}

		// Handle media uploads
		fileURLs := make([]string, 0)
		if files := c.Request.MultipartForm.File["media"]; len(files) > 0 {
			for _, fileHeader := range files {
				if fileHeader.Size > 50*1024*1024 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Media file must be under 50MB"})
					return
				}

				url, err := tc.supabase.UploadThreadFile(c.Request.Context(), fileHeader)
				if err != nil {
					tc.logger.Errorf("Failed to upload file to Supabase: %v", err)
					continue
				}
				fileURLs = append(fileURLs, url)
			}
		}

		// Parse category IDs
		var categoryIDs []int32
		if categoryIDsStr != "" {
			for _, idStr := range strings.Split(categoryIDsStr, ",") {
				id, err := strconv.Atoi(strings.TrimSpace(idStr))
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
					return
				}
				categoryIDs = append(categoryIDs, int32(id))
			}
		}

		// Parse hashtags
		var hashtags []string
		if hashtagsStr != "" {
			for _, hashtag := range strings.Split(hashtagsStr, ",") {
				hashtag = strings.TrimSpace(hashtag)
				if hashtag != "" {
					hashtags = append(hashtags, hashtag)
				}
			}
		}

		// Parse mentions
		var mentions []string
		if mentionsStr != "" {
			for _, mention := range strings.Split(mentionsStr, ",") {
				mention = strings.TrimSpace(mention)
				if mention != "" {
					mentions = append(mentions, mention)
				}
			}
		}

		// Parse reply policy
		var replyPolicyEnum proto.ReplyPolicy
		if replyPolicy != "" {
			switch replyPolicy {
			case "EVERYONE":
				replyPolicyEnum = proto.ReplyPolicy_EVERYONE
			case "ACCOUNTS_YOU_FOLLOW":
				replyPolicyEnum = proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW
			case "VERIFIED_ACCOUNTS":
				replyPolicyEnum = proto.ReplyPolicy_VERIFIED_ACCOUNTS
			case "ONLY_MENTIONED":
				replyPolicyEnum = proto.ReplyPolicy_ONLY_MENTIONED
			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reply policy"})
				return
			}
		}

		var repostTextPtr *string
		if repostText != "" {
			repostTextPtr = &repostText
		}

		req := &proto.CreateRepostRequest{
			UserId:           userID,
			OriginalThreadId: originalThreadID,
			RepostText:       repostTextPtr,
			FileUrls:         fileURLs,
			CommunityId:      communityID,
			ReplyPolicy:      replyPolicyEnum,
			CategoryIds:      categoryIDs,
			Hashtags:         hashtags,
			Mentions:         mentions,
		}

		resp, err := tc.client.CreateRepost(c.Request.Context(), req)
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

// @Summary      Unrepost a thread
// @Description  Removes a repost of a thread for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.UnrepostThreadRequest  true  "Unrepost details (user_id, thread_id)"
// @Success      200  {object}  proto.UnrepostThreadResponse  "Thread unreposted successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      404  {object}  model.ErrorResponse  "Thread not found"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/unrepost [post]
func (tc *ThreadsClient) UnrepostThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.UnrepostThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			tc.logger.Debug("Error binding JSON in unreposting thread handler!")
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			tc.logger.Debug("Failed to find user id or thread id")
			return
		}

		resp, err := tc.client.UnrepostThread(c.Request.Context(), &req)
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

// @Summary      Get a thread by ID
// @Description  Retrieves a thread by its ID.
// @Tags         Threads
// @Produce      json
// @Param        thread_id  path  string  true  "Thread ID"
// @Success      200  {object}  gin.H  "Thread details"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id} [get]
func (tc *ThreadsClient) GetThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		threadID := c.Param("thread_id")
		if threadID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "thread_id is required"})
			return
		}

		userID := c.Query("user_id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		req := &proto.GetThreadRequest{ThreadId: threadID, UserId: userID}
		resp, err := tc.client.GetThread(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		// Map the response including reply_count
		c.JSON(http.StatusOK, gin.H{
			"thread": mapThreadResponse(resp.Thread),
		})
	}
}

// @Summary      Get threads with filters
// @Description  Retrieves a list of threads with pagination and filtering options.
// @Tags         Threads
// @Produce      json
// @Param        user_id        query  string  true  "User ID"
// @Param        page_size      query  string  false  "Number of items per page"
// @Param        next_page_token query  string  false  "Token for next page"
// @Param        community_id   query  string  false  "Community ID"
// @Param        user_ids       query  string  false  "Comma-separated user IDs"
// @Param        sort_by        query  string  false  "Sort by field (e.g., created_at)"
// @Param        sort_order     query  string  false  "Sort order (e.g., DESC)"
// @Param        get_pinned_first query  string  false  "Prioritize pinned threads first (true/false)"  // New parameter
// @Success      200  {object}  gin.H  "List of threads with next page token"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or invalid page_size"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads [get]
func (tc *ThreadsClient) GetThreadsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		pageSizeStr := c.Query("page_size")
		nextPageToken := c.Query("next_page_token")
		communityID := c.Query("community_id")
		userIDsStr := c.Query("user_ids")
		sortBy := c.Query("sort_by")
		sortOrder := c.Query("sort_order")
		getPinnedFirstStr := c.Query("get_pinned_first") // New query parameter

		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		pageSize := parseInt32(pageSizeStr)
		if pageSize <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be greater than 0"})
			return
		}

		var getPinnedFirst bool
		var getPinnedFirstPtr *bool
		if getPinnedFirstStr != "" {
			var err error
			getPinnedFirst, err = strconv.ParseBool(getPinnedFirstStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "get_pinned_first must be true or false"})
				return
			}
			getPinnedFirstPtr = &getPinnedFirst
		}

		var userIDs []string
		if userIDsStr != "" {
			userIDs = splitCommaSeparated(userIDsStr)
		}

		req := &proto.GetThreadsRequest{
			UserId:         userID,
			PageSize:       pageSize,
			NextPageToken:  nextPageToken,
			CommunityId:    communityID,
			UserIds:        userIDs,
			SortBy:         sortBy,
			SortOrder:      sortOrder,
			GetPinnedFirst: getPinnedFirstPtr, // Pass the new parameter
		}

		resp, err := tc.client.GetThreads(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		// Map the response including reply_count
		c.JSON(http.StatusOK, gin.H{
			"threads":       mapThreadsResponse(resp.Threads),
			"nextPageToken": resp.NextPageToken,
		})
	}
}

// @Summary      Get replies for a thread
// @Description  Retrieves a list of replies for a specific thread with pagination.
// @Tags         Threads
// @Produce      json
// @Param        thread_id  path  string  true  "Thread ID"
// @Param        page_size  query  string  false  "Number of items per page"
// @Param        page       query  string  false  "Page number"
// @Param        sort_by    query  string  false  "Sort by field (e.g., created_at)"
// @Param        sort_order query  string  false  "Sort order (e.g., ASC)"
// @Success      200  {object}  gin.H  "List of replies with total count"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing thread_id or invalid page_size"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/replies [get]
func (tc *ThreadsClient) GetRepliesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		threadID := c.Param("thread_id")
		pageSizeStr := c.Query("page_size")
		pageStr := c.Query("page")
		sortBy := c.Query("sort_by")
		sortOrder := c.Query("sort_order")
		userID := c.Query("user_id")

		if threadID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "thread_id is required"})
			return
		}

		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		pageSize := parseInt32(pageSizeStr)
		if pageSize <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be greater than 0"})
			return
		}

		req := &proto.GetRepliesRequest{
			ThreadId:  threadID,
			Page:      parseInt32(pageStr),
			PageSize:  pageSize,
			SortBy:    sortBy,
			SortOrder: sortOrder,
			UserId:    userID,
		}

		resp, err := tc.client.GetReplies(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		// Map the response including reply_count
		c.JSON(http.StatusOK, gin.H{
			"replies":    mapThreadsResponse(resp.Replies),
			"totalCount": resp.TotalCount,
		})
	}
}

// @Summary      Get bookmarked threads
// @Description  Retrieves a list of bookmarked threads for a user with pagination and optional search.
// @Tags         Threads
// @Produce      json
// @Param        user_id        query  string  true   "User ID"
// @Param        page_size      query  string  false  "Number of items per page"
// @Param        next_page_token query  string  false  "Token for next page"
// @Param        sort_by        query  string  false  "Sort by field (e.g., created_at)"
// @Param        sort_order     query  string  false  "Sort order (e.g., DESC)"
// @Param        search         query  string  false  "Search query for thread content"
// @Success      200  {object}  gin.H  "List of bookmarked threads with next page token"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or invalid page_size"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/bookmarks [get]
func (tc *ThreadsClient) GetBookmarkedThreadsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		pageSizeStr := c.Query("page_size")
		nextPageToken := c.Query("next_page_token")
		sortBy := c.Query("sort_by")
		sortOrder := c.Query("sort_order")
		searchQuery := c.Query("search")

		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		pageSize := parseInt32(pageSizeStr)
		if pageSize <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be greater than 0"})
			return
		}

		req := &proto.GetBookmarkedThreadsRequest{
			UserId:        userID,
			PageSize:      pageSize,
			NextPageToken: nextPageToken,
			SortBy:        sortBy,
			SortOrder:     sortOrder,
			SearchQuery:   searchQuery,
		}

		resp, err := tc.client.GetBookmarkedThreads(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"threads":       mapThreadsResponse(resp.Threads),
			"nextPageToken": resp.NextPageToken,
		})
	}
}

func mapThreadResponse(thread *proto.Thread) gin.H {
	return gin.H{
		"id":                  thread.Id,
		"user_id":             thread.UserId,
		"content":             thread.Content,
		"poll":                thread.Poll,
		"file_urls":           thread.FileUrls,
		"created_at":          thread.CreatedAt,
		"is_advertisement":    thread.IsAdvertisement,
		"reply_to_thread_id":  thread.ReplyToThreadId,
		"repost_of_thread_id": thread.RepostOfThreadId,
		"repost_text":         thread.RepostText,
		"categories":          thread.Categories,
		"reply_policy":        thread.ReplyPolicy.String(),
		"like_count":          thread.LikeCount,
		"repost_count":        thread.RepostCount,
		"reply_count":         thread.ReplyCount,
		"is_pinned":           thread.IsPinned,
		"is_liked":            thread.IsLiked,
		"is_bookmarked":       thread.IsBookmarked,
		"community_id":        thread.CommunityId,
		"is_replied":          thread.IsReplied,
		"is_reposted":         thread.IsReposted,
		"hashtags":            thread.Hashtags,
		"mentions":            thread.Mentions,
		"bookmark_count":      thread.BookmarkCount,
	}
}

// Helper function to map multiple proto.Threads
func mapThreadsResponse(threads []*proto.Thread) []gin.H {
	var mappedThreads []gin.H
	for _, thread := range threads {
		mappedThreads = append(mappedThreads, mapThreadResponse(thread))
	}
	return mappedThreads
}

// @Summary      Get media for a thread
// @Description  Retrieves media URLs associated with a thread.
// @Tags         Threads
// @Produce      json
// @Param        thread_id  path  string  true  "Thread ID"
// @Success      200  {object}  proto.GetThreadMediaResponse  "Media retrieved successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/media [get]
func (tc *ThreadsClient) GetThreadMediaHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		threadID := c.Param("thread_id")
		if threadID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "thread_id is required"})
			return
		}

		req := &proto.GetThreadMediaRequest{ThreadId: threadID}
		resp, err := tc.client.GetThreadMedia(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Like a thread
// @Description  Likes a thread for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.LikeThreadRequest  true  "Like details (user_id, thread_id)"
// @Success      200  {object}  proto.LikeThreadResponse  "Thread liked successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/like [post]
func (tc *ThreadsClient) LikeThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.LikeThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			return
		}

		resp, err := tc.client.LikeThread(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Unlike a thread
// @Description  Removes a like from a thread for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.UnlikeThreadRequest  true  "Unlike details (user_id, thread_id)"
// @Success      200  {object}  proto.UnlikeThreadResponse  "Thread unliked successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/unlike [post]
func (tc *ThreadsClient) UnlikeThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.UnlikeThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			tc.logger.Debug("Error binding JSON!")
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			tc.logger.Debug("Error unreposting: user_id and thread_id are required")
			return
		}

		resp, err := tc.client.UnlikeThread(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Bookmark a thread
// @Description  Bookmarks a thread for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.BookmarkThreadRequest  true  "Bookmark details (user_id, thread_id)"
// @Success      200  {object}  proto.BookmarkThreadResponse  "Thread bookmarked successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/bookmark [post]
func (tc *ThreadsClient) BookmarkThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.BookmarkThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			return
		}

		resp, err := tc.client.BookmarkThread(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Unbookmark a thread
// @Description  Removes a bookmark from a thread for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.UnbookmarkThreadRequest  true  "Unbookmark details (user_id, thread_id)"
// @Success      200  {object}  proto.UnbookmarkThreadResponse  "Thread unbookmarked successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/unbookmark [post]
func (tc *ThreadsClient) UnbookmarkThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.UnbookmarkThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			return
		}

		resp, err := tc.client.UnbookmarkThread(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Delete a thread
// @Description  Deletes a thread (soft delete) for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.DeleteThreadRequest  true  "Delete details (user_id, thread_id)"
// @Success      200  {object}  proto.DeleteThreadResponse  "Thread deleted successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/delete [delete]
func (tc *ThreadsClient) DeleteThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.DeleteThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			return
		}

		resp, err := tc.client.DeleteThread(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Pin a thread
// @Description  Pins a thread for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.PinThreadRequest  true  "Pin details (user_id, thread_id)"
// @Success      200  {object}  proto.PinThreadResponse  "Thread pinned successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/pin [post]
func (tc *ThreadsClient) PinThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.PinThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			return
		}

		resp, err := tc.client.PinThread(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Unpin a thread
// @Description  Unpins a thread for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.UnpinThreadRequest  true  "Unpin details (user_id, thread_id)"
// @Success      200  {object}  proto.UnpinThreadResponse  "Thread unpinned successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/unpin [post]
func (tc *ThreadsClient) UnpinThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.UnpinThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			return
		}

		resp, err := tc.client.UnpinThread(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Cast a vote on a poll
// @Description  Casts a vote on a specific poll option for a user.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.CastPollVoteRequest  true  "Vote details (user_id, poll_id, poll_option_id)"
// @Success      200  {object}  proto.CastPollVoteResponse  "Vote cast successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id, poll_id, or poll_option_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/poll/vote [post]
func (tc *ThreadsClient) CastPollVoteHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.CastPollVoteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.PollId == "" || req.PollOptionId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id, poll_id, and poll_option_id are required"})
			return
		}

		resp, err := tc.client.CastPollVote(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.AlreadyExists, codes.NotFound, codes.InvalidArgument:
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

// @Summary      Create a new category
// @Description  Creates a new category (admin only)
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Param        request  body  proto.CreateCategoryRequest  true  "Category details"
// @Success      200  {object}  proto.CreateCategoryResponse  "Category created successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/categories [post]
func (tc *ThreadsClient) CreateCategoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.CreateCategoryRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		resp, err := tc.client.CreateCategory(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Get a category by ID
// @Description  Retrieves a category by its ID (admin only)
// @Tags         Categories
// @Produce      json
// @Param        id  path  string  true  "Category ID"
// @Success      200  {object}  proto.GetCategoryResponse  "Category retrieved successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid ID"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/categories/{id} [get]
func (tc *ThreadsClient) GetCategoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		categoryID := c.Param("id")
		if categoryID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
			return
		}

		req := &proto.GetCategoryRequest{Id: categoryID}
		resp, err := tc.client.GetCategory(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				if st.Code() == codes.NotFound {
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				} else {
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

// @Summary      Update a category
// @Description  Updates an existing category (admin only)
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Param        id  path  string  true  "Category ID"
// @Param        request  body  proto.UpdateCategoryRequest  true  "Updated category details"
// @Success      200  {object}  proto.UpdateCategoryResponse  "Category updated successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/categories/{id} [put]
func (tc *ThreadsClient) UpdateCategoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		categoryID := c.Param("id")
		if categoryID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
			return
		}

		var req proto.UpdateCategoryRequest
		req.Id = categoryID
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		resp, err := tc.client.UpdateCategory(c.Request.Context(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				if st.Code() == codes.NotFound {
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				} else {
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

// @Summary      Delete a category
// @Description  Soft-deletes a category by its ID (admin only)
// @Tags         Categories
// @Produce      json
// @Param        id  path  string  true  "Category ID"
// @Success      200  {object}  proto.DeleteCategoryResponse  "Category deleted successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid ID"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/categories/{id} [delete]
func (tc *ThreadsClient) DeleteCategoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		categoryID := c.Param("id")
		if categoryID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
			return
		}

		req := &proto.DeleteCategoryRequest{Id: categoryID}
		resp, err := tc.client.DeleteCategory(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				if st.Code() == codes.NotFound {
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				} else {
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

// @Summary      Get all categories
// @Description  Retrieves all non-deleted categories (admin only)
// @Tags         Categories
// @Produce      json
// @Success      200  {object}  proto.GetCategoriesResponse  "Categories retrieved successfully"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/categories [get]
func (tc *ThreadsClient) GetCategoriesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		req := &proto.GetCategoriesRequest{}
		resp, err := tc.client.GetCategories(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Get trending hashtags
// @Description  Retrieves the top 5 trending hashtags based on thread usage, with an optional time range filter.
// @Tags         Threads
// @Produce      json
// @Param        limit         query  string  false  "Number of hashtags (max 5, default 5)"
// @Param        time_range    query  string  false  "Time range filter (e.g., 24h, 7d)"
// @Success      200  {object}  gin.H  "List of trending hashtags"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid limit or time range"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/trending-hashtags [get]
func (tc *ThreadsClient) GetTrendingHashtagsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if tc.client == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Service unavailable"})
			return
		}

		limitStr := c.Query("limit")

		limit := parseInt32(limitStr)
		if limit <= 0 {
			limit = 5
		}

		req := &proto.GetTrendingHashtagsRequest{
			Limit: int32(limit),
		}

		resp, err := tc.client.GetTrendingHashtags(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		hashtags := make([]gin.H, len(resp.HashtagTrends))
		for i, trend := range resp.HashtagTrends {
			hashtags[i] = gin.H{
				"hashtag":      trend.Hashtag,
				"thread_count": trend.ThreadCount,
			}
		}

		c.JSON(http.StatusOK, gin.H{"hashtags": hashtags})
	}
}

// parseInt32 converts a string to int32, returning 0 if empty or invalid.
func parseInt32(s string) int32 {
	if s == "" {
		return 0
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return int32(i)
}

// splitCommaSeparated splits a comma-separated string into a slice of strings.
func splitCommaSeparated(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// @Summary      Get reply threads for a user
// @Description  Retrieves a list of threads where the user is the author and the thread is a reply, with pagination.
// @Tags         Threads
// @Produce      json
// @Param        user_id        query  string  true   "User ID"
// @Param        page_size      query  string  false  "Number of items per page"
// @Param        next_page_token query  string  false  "Token for next page"
// @Param        sort_by        query  string  false  "Sort by field (e.g., created_at)"
// @Param        sort_order     query  string  false  "Sort order (e.g., DESC)"
// @Param        get_pinned_first query  string  false  "Prioritize pinned threads first (true/false)"  // New parameter
// @Success      200  {object}  gin.H  "List of reply threads with next page token"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or invalid page_size"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/replies [get]
func (tc *ThreadsClient) GetReplyThreadsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		pageSizeStr := c.Query("page_size")
		nextPageToken := c.Query("next_page_token")
		sortBy := c.Query("sort_by")
		sortOrder := c.Query("sort_order")
		getPinnedFirstStr := c.Query("get_pinned_first") // New query parameter

		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		pageSize := parseInt32(pageSizeStr)
		if pageSize <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be greater than 0"})
			return
		}

		var getPinnedFirst bool
		var getPinnedFirstPtr *bool
		if getPinnedFirstStr != "" {
			var err error
			getPinnedFirst, err = strconv.ParseBool(getPinnedFirstStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "get_pinned_first must be true or false"})
				return
			}
			getPinnedFirstPtr = &getPinnedFirst
		}

		req := &proto.GetReplyThreadsRequest{
			UserId:         userID,
			PageSize:       pageSize,
			NextPageToken:  nextPageToken,
			SortBy:         sortBy,
			SortOrder:      sortOrder,
			GetPinnedFirst: getPinnedFirstPtr, // Pass the new parameter
		}

		resp, err := tc.client.GetReplyThreads(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"threads":       mapThreadsResponse(resp.Threads),
			"nextPageToken": resp.NextPageToken,
		})
	}
}

// @Summary      Get liked threads for a user
// @Description  Retrieves a list of threads liked by a user with pagination.
// @Tags         Threads
// @Produce      json
// @Param        user_id        query  string  true   "User ID"
// @Param        page_size      query  string  false  "Number of items per page"
// @Param        next_page_token query  string  false  "Token for next page"
// @Param        sort_by        query  string  false  "Sort by field (e.g., created_at)"
// @Param        sort_order     query  string  false  "Sort order (e.g., DESC)"
// @Success      200  {object}  gin.H  "List of liked threads with next page token"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or invalid page_size"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/likes [get]
func (tc *ThreadsClient) GetLikedThreadsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		pageSizeStr := c.Query("page_size")
		nextPageToken := c.Query("next_page_token")
		sortBy := c.Query("sort_by")
		sortOrder := c.Query("sort_order")

		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		pageSize := parseInt32(pageSizeStr)
		if pageSize <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be greater than 0"})
			return
		}

		req := &proto.GetLikedThreadsRequest{
			UserId:        userID,
			PageSize:      pageSize,
			NextPageToken: nextPageToken,
			SortBy:        sortBy,
			SortOrder:     sortOrder,
		}

		resp, err := tc.client.GetLikedThreads(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"threads":       mapThreadsResponse(resp.Threads),
			"nextPageToken": resp.NextPageToken,
		})
	}
}

func (tc *ThreadsClient) GetThreadsByHashtagHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		hashtag := c.Query("hashtag")
		pageSizeStr := c.Query("page_size")
		nextPageToken := c.Query("next_page_token")

		if hashtag == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "hashtag is required"})
			return
		}

		pageSize := parseInt32(pageSizeStr)
		if pageSize <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be greater than 0"})
			return
		}

		req := &proto.GetThreadsByHashtagRequest{
			Hashtag:       hashtag,
			NextPageToken: nextPageToken,
			PageSize:      pageSize,
		}

		resp, err := tc.client.GetThreadsByHashtag(c.Request.Context(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"threads":       mapThreadsResponse(resp.Threads),
			"nextPageToken": resp.NextPageToken,
		})
	}
}

// @Summary      Explore threads
// @Description  Retrieves a list of threads based on the selected tab (TOP or LATEST) and optional search query.
// @Tags         Threads
// @Produce      json
// @Param        user_id      query  string  true  "User ID"
// @Param        tab          query  string  true  "Tab to explore (TOP or LATEST)"
// @Param        search_query query  string  false  "Search query to filter threads by content"
// @Success      200  {object}  gin.H  "List of explored threads"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or invalid tab"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/explore [get]
func (tc *ThreadsClient) ExploreThreadsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		tab := c.Query("tab")
		searchQuery := c.Query("search_query")

		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		if tab == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tab is required"})
			return
		}

		// Validate and convert tab to proto.ExploreTab
		var exploreTab proto.ExploreTab
		switch strings.ToUpper(tab) {
		case "TOP":
			exploreTab = proto.ExploreTab_TOP
		case "LATEST":
			exploreTab = proto.ExploreTab_LATEST
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "tab must be TOP or LATEST"})
			return
		}

		req := &proto.ExploreThreadsRequest{
			UserId:      userID,
			Tab:         exploreTab,
			SearchQuery: searchQuery,
		}

		resp, err := tc.client.ExploreThreads(c.Request.Context(), req)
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

		// Map the response
		c.JSON(http.StatusOK, gin.H{
			"threads": mapThreadsResponse(resp.Threads),
		})
	}
}
