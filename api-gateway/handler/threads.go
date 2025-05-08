package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"github.com/torpadeka/ay-com/api-gateway/storage"
	"google.golang.org/grpc"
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
// @Description  Creates a new thread with optional media attachments (images, videos, files) uploaded to Supabase.
// @Tags         Threads
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id          formData  string  true  "User ID"
// @Param        content          formData  string  true  "Thread content"
// @Param        media            formData  file    false  "Media files (jpg, png, jpeg, mp4, etc., max 10MB each)"
// @Success      200  {object}  proto.CreateThreadResponse  "Thread created successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or content"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads [post]
func (tc *ThreadsClient) CreateThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		userID := c.Request.FormValue("user_id")
		content := c.Request.FormValue("content")

		if userID == "" || content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and content are required"})
			return
		}

		// Handle media uploads
		fileURLs := make([]string, 0)
		if files := c.Request.MultipartForm.File["media"]; len(files) > 0 {
			for _, fileHeader := range files {
				if fileHeader.Size > 10*1024*1024 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Media file must be under 10MB"})
					return
				}

				// Use the revised UploadThreadFile method
				pathPrefix := fmt.Sprintf("threads/%s", userID)
				url, err := tc.supabase.UploadThreadFile(c.Request.Context(), fileHeader, pathPrefix)
				if err != nil {
					tc.logger.Errorf("Failed to upload file to Supabase: %v", err)
					continue
				}
				fileURLs = append(fileURLs, url)
			}
		}

		req := &proto.CreateThreadRequest{
			UserId:   userID,
			Content:  content,
			FileUrls: fileURLs, // Updated to match proto field name
		}

		resp, err := tc.client.CreateThread(c.Request.Context(), req)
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

// @Summary      Update an existing thread
// @Description  Updates a thread's content and optional media attachments.
// @Tags         Threads
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id          formData  string  true  "User ID"
// @Param        thread_id        formData  string  true  "Thread ID"
// @Param        content          formData  string  false  "Updated thread content"
// @Param        media            formData  file    false  "New media files (jpg, png, jpeg, mp4, etc., max 10MB each)"
// @Success      200  {object}  proto.UpdateThreadResponse  "Thread updated successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id} [put]
func (tc *ThreadsClient) UpdateThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		userID := c.Request.FormValue("user_id")
		threadID := c.Param("thread_id")
		content := c.Request.FormValue("content")

		if userID == "" || threadID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
			return
		}

		// Handle media uploads
		fileURLs := make([]string, 0)
		if files := c.Request.MultipartForm.File["media"]; len(files) > 0 {
			for _, fileHeader := range files {
				if fileHeader.Size > 10*1024*1024 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Media file must be under 10MB"})
					return
				}

				// Use the revised UploadThreadFile method
				pathPrefix := fmt.Sprintf("threads/%s", threadID)
				url, err := tc.supabase.UploadThreadFile(c.Request.Context(), fileHeader, pathPrefix)
				if err != nil {
					tc.logger.Errorf("Failed to upload file to Supabase: %v", err)
					continue
				}
				fileURLs = append(fileURLs, url)
			}
		}

		req := &proto.UpdateThreadRequest{
			UserId:   userID,
			ThreadId: threadID,
			Content:  content,
			FileUrls: fileURLs, // Updated to match proto field name
		}

		resp, err := tc.client.UpdateThread(c.Request.Context(), req)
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

// @Summary      Create a reply to a thread
// @Description  Creates a reply to a thread with optional media attachments.
// @Tags         Threads
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id          formData  string  true  "User ID"
// @Param        parent_thread_id formData  string  true  "Parent thread ID"
// @Param        content          formData  string  true  "Reply content"
// @Param        media            formData  file    false  "Media files (jpg, png, jpeg, mp4, etc., max 10MB each)"
// @Success      200  {object}  proto.CreateReplyResponse  "Reply created successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id, parent_thread_id, or content"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{parent_thread_id}/replies [post]
func (tc *ThreadsClient) CreateReplyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		userID := c.Request.FormValue("user_id")
		parentThreadID := c.Param("parent_thread_id")
		content := c.Request.FormValue("content")

		if userID == "" || parentThreadID == "" || content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id, parent_thread_id, and content are required"})
			return
		}

		// Handle media uploads
		fileURLs := make([]string, 0)
		if files := c.Request.MultipartForm.File["media"]; len(files) > 0 {
			for _, fileHeader := range files {
				if fileHeader.Size > 10*1024*1024 {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Media file must be under 10MB"})
					return
				}

				// Use the revised UploadThreadFile method
				pathPrefix := fmt.Sprintf("threads/%s", parentThreadID)
				url, err := tc.supabase.UploadThreadFile(c.Request.Context(), fileHeader, pathPrefix)
				if err != nil {
					tc.logger.Errorf("Failed to upload file to Supabase: %v", err)
					continue
				}
				fileURLs = append(fileURLs, url)
			}
		}

		req := &proto.CreateReplyRequest{
			UserId:         userID,
			ParentThreadId: parentThreadID,
			Content:        content,
			FileUrls:       fileURLs, // Updated to match proto field name
		}

		resp, err := tc.client.CreateReply(c.Request.Context(), req)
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

// @Summary      Create a repost of a thread
// @Description  Creates a repost of an existing thread.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.CreateRepostRequest  true  "Repost details (user_id, original_thread_id)"
// @Success      200  {object}  proto.CreateRepostResponse  "Repost created successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or original_thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/repost [post]
func (tc *ThreadsClient) CreateRepostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.CreateRepostRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.OriginalThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and original_thread_id are required"})
			return
		}

		resp, err := tc.client.CreateRepost(c.Request.Context(), &req)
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

// @Summary      Get a specific thread
// @Description  Retrieves details of a specific thread by thread_id.
// @Tags         Threads
// @Produce      json
// @Param        thread_id  path  string  true  "Thread ID"
// @Success      200  {object}  proto.GetThreadResponse  "Thread retrieved successfully"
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

		req := &proto.GetThreadRequest{ThreadId: threadID}
		resp, err := tc.client.GetThread(c.Request.Context(), req)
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

// @Summary      Get threads for a user
// @Description  Retrieves a paginated list of threads for a user based on a tab and page parameters.
// @Tags         Threads
// @Produce      json
// @Param        user_id         query  string  true   "User ID"
// @Param        tab             query  string  true   "Tab filter (e.g., 'following', 'for_you')"
// @Param        page_size       query  int32   true   "Number of threads per page"
// @Param        next_page_token query  string  false  "Token for the next page"
// @Success      200  {object}  proto.GetThreadsResponse  "Threads retrieved successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id, tab, or invalid page_size"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads [get]
func (tc *ThreadsClient) GetThreadsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		tab := c.Query("tab")
		pageSizeStr := c.Query("page_size")
		nextPageToken := c.Query("next_page_token")

		if userID == "" || tab == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and tab are required"})
			return
		}

		pageSize := parseInt32(pageSizeStr)
		if pageSize <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be greater than 0"})
			return
		}

		req := &proto.GetThreadsRequest{
			UserId:        userID,
			Tab:           tab,
			PageSize:      pageSize,
			NextPageToken: nextPageToken, // Updated to use next_page_token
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

		c.JSON(http.StatusOK, resp)
	}

}

// @Summary      Get replies for a thread
// @Description  Retrieves a paginated list of replies for a thread with sorting options.
// @Tags         Threads
// @Produce      json
// @Param        thread_id  path  string  true  "Thread ID"
// @Param        page_size  query  int32   true  "Number of replies per page"
// @Param        page       query  int32   false  "Page number"
// @Param        sort_by    query  string  false  "Sort by field (e.g., 'created_at')"
// @Param        sort_order query  string  false  "Sort order (e.g., 'asc', 'desc')"
// @Success      200  {object}  proto.GetRepliesResponse  "Replies retrieved successfully"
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

		if threadID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "thread_id is required"})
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

		c.JSON(http.StatusOK, resp)
	}
}

// @Summary      Get media for a thread
// @Description  Retrieves media associated with a specific thread.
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
// @Description  Allows a user to like a thread.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.LikeThreadRequest  true  "Like details (user_id, thread_id)"
// @Success      200  {object}  proto.LikeThreadResponse  "Thread liked successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/like [post]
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
// @Description  Allows a user to unlike a thread.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.UnlikeThreadRequest  true  "Unlike details (user_id, thread_id)"
// @Success      200  {object}  proto.UnlikeThreadResponse  "Thread unliked successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/unlike [post]
func (tc *ThreadsClient) UnlikeThreadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.UnlikeThreadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ThreadId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and thread_id are required"})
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
// @Description  Allows a user to bookmark a thread.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.BookmarkThreadRequest  true  "Bookmark details (user_id, thread_id)"
// @Success      200  {object}  proto.BookmarkThreadResponse  "Thread bookmarked successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/bookmark [post]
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
// @Description  Allows a user to unbookmark a thread.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.UnbookmarkThreadRequest  true  "Unbookmark details (user_id, thread_id)"
// @Success      200  {object}  proto.UnbookmarkThreadResponse  "Thread unbookmarked successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/unbookmark [post]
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
// @Description  Deletes a thread and its associated media from Supabase.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.DeleteThreadRequest  true  "Delete details (user_id, thread_id)"
// @Success      200  {object}  proto.DeleteThreadResponse  "Thread deleted successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id} [delete]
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

		// Delete media files from Supabase
		if err := tc.supabase.DeleteFolder(fmt.Sprintf("threads/%s", req.ThreadId)); err != nil {
			tc.logger.Errorf("Failed to delete thread media from Supabase: %v", err)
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
// @Description  Allows a user to pin a thread.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.PinThreadRequest  true  "Pin details (user_id, thread_id)"
// @Success      200  {object}  proto.PinThreadResponse  "Thread pinned successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/pin [post]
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
// @Description  Allows a user to unpin a thread.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.UnpinThreadRequest  true  "Unpin details (user_id, thread_id)"
// @Success      200  {object}  proto.UnpinThreadResponse  "Thread unpinned successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id or thread_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/unpin [post]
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

// @Summary      Send a thread in a message
// @Description  Sends a thread to another user as a message.
// @Tags         Threads
// @Accept       json
// @Produce      json
// @Param        request  body  proto.SendThreadInMessageRequest  true  "Message details (user_id, thread_id, recipient_id)"
// @Success      200  {object}  proto.SendThreadInMessageResponse  "Thread sent successfully"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing user_id, thread_id, or recipient_id"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/threads/{thread_id}/send [post]
func (tc *ThreadsClient) SendThreadInMessageHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.SendThreadInMessageRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.UserId == "" || req.ThreadId == "" || req.RecipientId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id, thread_id, and recipient_id are required"})
			return
		}

		resp, err := tc.client.SendThreadInMessage(c.Request.Context(), &req)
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

func parseInt32(value string) int32 {
	if value == "" {
		return 0
	}
	val, _ := strconv.Atoi(value)
	return int32(val)
}
