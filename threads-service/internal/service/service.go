package service

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/torpadeka/ay-com/threads-service/internal/logger"
	"github.com/torpadeka/ay-com/threads-service/internal/model"
	"github.com/torpadeka/ay-com/threads-service/internal/rabbitmq"
	"github.com/torpadeka/ay-com/threads-service/internal/repository"
	"github.com/torpadeka/ay-com/threads-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// ThreadMessage defines the structure for RabbitMQ messages for scheduled threads.
type ThreadMessage struct {
	ThreadID    int       `json:"thread_id"`
	ScheduledAt time.Time `json:"scheduled_at"`
}

type ThreadsService struct {
	proto.UnimplementedThreadServiceServer
	repo     *repository.ThreadRepository
	logger   *logger.Logger
	rabbitMQ *rabbitmq.RabbitMQClient
}

// mapThreadToProto maps a model.Thread to a proto.Thread, including user interaction states.
func (s *ThreadsService) mapThreadToProto(ctx context.Context, thread *model.Thread, userID int) *proto.Thread {
	var replyToThreadID string
	if thread.ReplyToThreadID != nil {
		replyToThreadID = strconv.Itoa(*thread.ReplyToThreadID)
	}

	var repostOfThreadID string
	if thread.RepostOfThreadID != nil {
		repostOfThreadID = strconv.Itoa(*thread.RepostOfThreadID)
	}

	var poll *proto.Poll
	if thread.PollData.ID != 0 { // Check if PollData exists
		var options []string
		json.Unmarshal([]byte(thread.PollData.Options), &options)
		poll = &proto.Poll{
			Question: thread.PollData.Question,
			Options:  options,
		}
	}

	var files []*proto.File
	for _, f := range thread.FilesData {
		files = append(files, &proto.File{
			FileUrl:    f.FileURL,
			FileType:   mapFileTypeToProto(model.FileTypeEnum(f.FileType)),
			OrderIndex: int32(f.OrderIndex),
		})
	}

	var replyPolicy proto.ReplyPolicy
	switch thread.ReplyPolicy { // Removed string() casts
	case model.ReplyPolicyEnumEveryone:
		replyPolicy = proto.ReplyPolicy_EVERYONE
	case model.ReplyPolicyEnumAccountsYouFollow:
		replyPolicy = proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW
	case model.ReplyPolicyEnumVerifiedAccounts:
		replyPolicy = proto.ReplyPolicy_VERIFIED_ACCOUNTS
	}

	isLiked := false
	if userID != 0 {
		var err error
		isLiked, err = s.repo.CheckLikeExists(ctx, userID, int(thread.ID))
		if err != nil {
			s.logger.Errorf("Failed to check like existence: %v", err)
			// Log error but proceed with default value
		}
	}

	isBookmarked := false
	if userID != 0 {
		var err error
		isBookmarked, err = s.repo.CheckBookmarkExists(ctx, userID, int(thread.ID))
		if err != nil {
			s.logger.Errorf("Failed to check bookmark existence: %v", err)
			// Log error but proceed with default value
		}
	}

	return &proto.Thread{
		Id:               strconv.Itoa(int(thread.ID)),
		UserId:           strconv.Itoa(thread.UserID),
		Content:          thread.Content,
		Poll:             poll,
		Files:            files,
		CreatedAt:        thread.CreatedAt.Format(time.RFC3339),
		IsAdvertisement:  thread.IsAdvertisement,
		ReplyToThreadId:  replyToThreadID,
		RepostOfThreadId: repostOfThreadID,
		RepostText:       thread.RepostText,
		Categories:       splitCategories(thread.Categories),
		ReplyPolicy:      replyPolicy,
		LikeCount:        int32(thread.LikeCount),
		RepostCount:      int32(thread.RepostCount),
		BookmarkCount:    int32(thread.BookmarkCount),
		IsPinned:         thread.IsPinned,
		IsLiked:          isLiked,
		IsBookmarked:     isBookmarked,
	}
}

func NewThreadsService(repo *repository.ThreadRepository, logger *logger.Logger, rabbitMQURL, rabbitMQQueue string) (*ThreadsService, error) {
	rabbitMQClient, err := rabbitmq.NewRabbitMQClient(rabbitMQURL, rabbitMQQueue, logger)
	if err != nil {
		logger.Error("Failed to initialize RabbitMQ client: " + err.Error())
		return nil, err
	}

	return &ThreadsService{
		repo:     repo,
		logger:   logger,
		rabbitMQ: rabbitMQClient,
	}, nil
}

func (s *ThreadsService) CreateThread(ctx context.Context, req *proto.CreateThreadRequest) (*proto.CreateThreadResponse, error) {
	s.logger.Debug("Creating Thread...")

	// Validate request
	if req.UserId == "" || req.Content == "" {
		s.logger.Error("Missing required fields in CreateThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and content are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	// Parse ScheduledAt if provided
	var scheduledAt *time.Time
	isScheduled := false
	if req.ScheduledAt != "" {
		parsedTime, err := time.Parse(time.RFC3339, req.ScheduledAt)
		if err != nil {
			s.logger.Errorf("Invalid scheduled_at format: %v", err)
			return nil, status.Error(codes.InvalidArgument, "Invalid scheduled_at format")
		}
		if parsedTime.Before(time.Now()) {
			s.logger.Error("Scheduled time is in the past")
			return nil, status.Error(codes.InvalidArgument, "Scheduled time cannot be in the past")
		}
		scheduledAt = &parsedTime
		isScheduled = true
	}

	// Map ReplyPolicy
	var replyPolicy model.ReplyPolicyEnum
	switch req.ReplyPolicy {
	case proto.ReplyPolicy_EVERYONE:
		replyPolicy = model.ReplyPolicyEnumEveryone
	case proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW:
		replyPolicy = model.ReplyPolicyEnumAccountsYouFollow
	case proto.ReplyPolicy_VERIFIED_ACCOUNTS:
		replyPolicy = model.ReplyPolicyEnumVerifiedAccounts
	default:
		s.logger.Error("Invalid reply policy")
		return nil, status.Error(codes.InvalidArgument, "Invalid reply policy")
	}

	// Create Thread model
	thread := &model.Thread{
		UserID:          userID,
		Content:         req.Content,
		ScheduledAt:     scheduledAt,
		Categories:      joinCategories(req.Categories),
		ReplyPolicy:     replyPolicy,
		IsAdvertisement: false,
	}

	// Create the thread in the database
	threadID, err := s.repo.CreateThread(ctx, thread)
	if err != nil {
		s.logger.Errorf("Failed to create thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create thread")
	}

	// Handle Poll if provided
	if req.Poll != nil {
		poll := &model.Poll{
			ThreadID: threadID,
			Question: req.Poll.Question,
			Options:  joinOptions(req.Poll.Options),
			Votes:    joinVotes(make([]int, len(req.Poll.Options))),
		}
		if err := s.repo.CreatePoll(ctx, poll); err != nil {
			s.logger.Errorf("Failed to create poll: %v", err)
			return nil, status.Error(codes.Internal, "Failed to create poll")
		}
	}

	// Handle Files if provided
	for _, file := range req.Files {
		if _, err := url.ParseRequestURI(file.FileUrl); err != nil {
			s.logger.Errorf("Invalid file URL: %s", file.FileUrl)
			return nil, status.Error(codes.InvalidArgument, "Invalid file URL")
		}
		fileModel := &model.File{
			ThreadID:   threadID,
			FileURL:    file.FileUrl,
			FileType:   string(mapFileType(file.FileType)),
			OrderIndex: int(file.OrderIndex),
		}
		if err := s.repo.CreateFile(ctx, fileModel); err != nil {
			s.logger.Errorf("Failed to create file: %v", err)
			return nil, status.Error(codes.Internal, "Failed to create file")
		}
	}

	// If scheduled, publish to RabbitMQ for delayed posting
	if isScheduled {
		threadMsg := ThreadMessage{
			ThreadID:    threadID,
			ScheduledAt: *scheduledAt,
		}
		if err := s.rabbitMQ.Publish(threadMsg); err != nil {
			s.logger.Errorf("Failed to publish scheduled thread to RabbitMQ: %v", err)
		}
	}

	s.logger.Infof("Thread created successfully: thread_id=%d", threadID)
	return &proto.CreateThreadResponse{
		ThreadId:  strconv.Itoa(threadID),
		Scheduled: isScheduled,
	}, nil
}

func (s *ThreadsService) CreateReply(ctx context.Context, req *proto.CreateReplyRequest) (*proto.CreateReplyResponse, error) {
	s.logger.Debug("Creating Reply...")

	if req.UserId == "" || req.ParentThreadId == "" || req.Content == "" {
		s.logger.Error("Missing required fields in CreateReplyRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID, parent thread ID, and content are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	parentThreadID, err := strconv.Atoi(req.ParentThreadId)
	if err != nil {
		s.logger.Errorf("Invalid parent thread ID: %s", req.ParentThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid parent thread ID")
	}

	parentThread, err := s.repo.GetThreadByID(ctx, parentThreadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Parent thread not found: %d", parentThreadID)
			return nil, status.Error(codes.NotFound, "Parent thread not found")
		}
		s.logger.Errorf("Failed to fetch parent thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch parent thread")
	}

	replyThread := &model.Thread{
		UserID:          userID,
		Content:         req.Content,
		ReplyToThreadID: &parentThreadID,
		Categories:      joinCategories(req.Categories),
		ReplyPolicy:     parentThread.ReplyPolicy,
	}

	replyThreadID, err := s.repo.CreateThread(ctx, replyThread)
	if err != nil {
		s.logger.Errorf("Failed to create reply thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create reply thread")
	}

	for _, file := range req.Files {
		if _, err := url.ParseRequestURI(file.FileUrl); err != nil {
			s.logger.Errorf("Invalid file URL: %s", file.FileUrl)
			return nil, status.Error(codes.InvalidArgument, "Invalid file URL")
		}
		fileModel := &model.File{
			ThreadID:   replyThreadID,
			FileURL:    file.FileUrl,
			FileType:   string(mapFileType(file.FileType)),
			OrderIndex: int(file.OrderIndex),
		}
		if err := s.repo.CreateFile(ctx, fileModel); err != nil {
			s.logger.Errorf("Failed to create file for reply: %v", err)
			return nil, status.Error(codes.Internal, "Failed to create file for reply")
		}
	}

	s.logger.Infof("Reply created successfully: thread_id=%d, parent_thread_id=%d", replyThreadID, parentThreadID)
	return &proto.CreateReplyResponse{
		ThreadId: strconv.Itoa(replyThreadID),
	}, nil
}

func (s *ThreadsService) CreateRepost(ctx context.Context, req *proto.CreateRepostRequest) (*proto.CreateRepostResponse, error) {
	s.logger.Debug("Creating Repost...")

	if req.UserId == "" || req.OriginalThreadId == "" {
		s.logger.Error("Missing required fields in CreateRepostRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and original thread ID are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	originalThreadID, err := strconv.Atoi(req.OriginalThreadId)
	if err != nil {
		s.logger.Errorf("Invalid original thread ID: %s", req.OriginalThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid original thread ID")
	}

	originalThread, err := s.repo.GetThreadByID(ctx, originalThreadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Original thread not found: %d", originalThreadID)
			return nil, status.Error(codes.NotFound, "Original thread not found")
		}
		s.logger.Errorf("Failed to fetch original thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch original thread")
	}

	repostThread := &model.Thread{
		UserID:           userID,
		Content:          originalThread.Content,
		RepostOfThreadID: &originalThreadID,
		RepostText:       req.RepostText,
		Categories:       originalThread.Categories,
		ReplyPolicy:      originalThread.ReplyPolicy,
	}

	repostThreadID, err := s.repo.CreateThread(ctx, repostThread)
	if err != nil {
		s.logger.Errorf("Failed to create repost thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create repost thread")
	}

	originalThread.RepostCount++
	if err := s.repo.UpdateThread(ctx, originalThread); err != nil {
		s.logger.Errorf("Failed to update repost count: %v", err)
	}

	s.logger.Infof("Repost created successfully: thread_id=%d, original_thread_id=%d", repostThreadID, originalThreadID)
	return &proto.CreateRepostResponse{
		ThreadId: strconv.Itoa(repostThreadID),
	}, nil
}

func (s *ThreadsService) GetThread(ctx context.Context, req *proto.GetThreadRequest) (*proto.GetThreadResponse, error) {
	s.logger.Debug("Fetching Thread...")

	if req.ThreadId == "" {
		s.logger.Error("Missing thread ID in GetThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "Thread ID is required")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	protoThread := s.mapThreadToProto(ctx, thread, 0) // Pass ctx explicitly
	s.logger.Infof("Thread fetched successfully: thread_id=%d", threadID)
	return &proto.GetThreadResponse{
		Thread: protoThread,
	}, nil
}

func (s *ThreadsService) GetThreads(ctx context.Context, req *proto.GetThreadsRequest) (*proto.GetThreadsResponse, error) {
	s.logger.Debug("Fetching Threads...")

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	offset := int((req.Page - 1) * req.PageSize)
	limit := int(req.PageSize)

	var threads []model.Thread
	var totalCount int64

	switch req.Tab {
	case "ForYou":
		threads, totalCount, err = s.repo.GetThreads(ctx, nil, nil, offset, limit, "created_at", "DESC")
	case "Following":
		threads, totalCount, err = s.repo.GetThreads(ctx, &userID, nil, offset, limit, "created_at", "DESC")
	case "Explore":
		threads, totalCount, err = s.repo.GetThreads(ctx, nil, &req.SearchQuery, offset, limit, req.SortBy, req.SortOrder)
	default:
		s.logger.Error("Invalid tab in GetThreadsRequest")
		return nil, status.Error(codes.InvalidArgument, "Invalid tab")
	}

	if err != nil {
		s.logger.Errorf("Failed to fetch threads: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch threads")
	}

	protoThreads := make([]*proto.Thread, len(threads))
	for i, thread := range threads {
		protoThreads[i] = s.mapThreadToProto(ctx, &thread, userID) // Pass ctx explicitly
	}

	s.logger.Infof("Threads fetched successfully: count=%d", len(threads))
	return &proto.GetThreadsResponse{
		Threads:    protoThreads,
		TotalCount: int32(totalCount),
	}, nil
}

func (s *ThreadsService) GetReplies(ctx context.Context, req *proto.GetRepliesRequest) (*proto.GetRepliesResponse, error) {
	s.logger.Debug("Fetching Replies...")

	if req.ThreadId == "" {
		s.logger.Error("Missing thread ID in GetRepliesRequest")
		return nil, status.Error(codes.InvalidArgument, "Thread ID is required")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	_, err = s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	offset := int((req.Page - 1) * req.PageSize)
	limit := int(req.PageSize)
	replies, totalCount, err := s.repo.GetReplies(ctx, threadID, offset, limit)
	if err != nil {
		s.logger.Errorf("Failed to fetch replies: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch replies")
	}

	protoReplies := make([]*proto.Thread, len(replies))
	for i, reply := range replies {
		protoReplies[i] = s.mapThreadToProto(ctx, &reply, 0) // Pass ctx explicitly
	}

	s.logger.Infof("Replies fetched successfully: thread_id=%d, count=%d", threadID, len(replies))
	return &proto.GetRepliesResponse{
		Replies:    protoReplies,
		TotalCount: int32(totalCount),
	}, nil
}

func (s *ThreadsService) GetThreadMedia(ctx context.Context, req *proto.GetThreadMediaRequest) (*proto.GetThreadMediaResponse, error) {
	s.logger.Debug("Fetching Thread Media...")

	if req.ThreadId == "" {
		s.logger.Error("Missing thread ID in GetThreadMediaRequest")
		return nil, status.Error(codes.InvalidArgument, "Thread ID is required")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	_, err = s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	files, err := s.repo.GetFilesByThreadID(ctx, threadID)
	if err != nil {
		s.logger.Errorf("Failed to fetch thread media: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread media")
	}

	protoFiles := make([]*proto.File, len(files))
	for i, file := range files {
		protoFiles[i] = &proto.File{
			FileUrl:    file.FileURL,
			FileType:   mapFileTypeToProto(model.FileTypeEnum(file.FileType)),
			OrderIndex: int32(file.OrderIndex),
		}
	}

	s.logger.Infof("Thread media fetched successfully: thread_id=%d, count=%d", threadID, len(files))
	return &proto.GetThreadMediaResponse{
		Files: protoFiles,
	}, nil
}

func (s *ThreadsService) LikeThread(ctx context.Context, req *proto.LikeThreadRequest) (*proto.LikeThreadResponse, error) {
	s.logger.Debug("Liking Thread...")

	if req.UserId == "" || req.ThreadId == "" {
		s.logger.Error("Missing required fields in LikeThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and thread ID are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	exists, err := s.repo.CheckLikeExists(ctx, userID, threadID)
	if err != nil {
		s.logger.Errorf("Failed to check like existence: %v", err)
		return nil, status.Error(codes.Internal, "Failed to check like existence")
	}
	if exists {
		s.logger.Info("User has already liked this thread")
		return &proto.LikeThreadResponse{Success: false}, nil
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	like := &model.Like{
		UserID:   userID,
		ThreadID: threadID,
	}
	if err := s.repo.CreateLike(ctx, like); err != nil {
		s.logger.Errorf("Failed to create like: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create like")
	}

	thread.LikeCount++
	if err := s.repo.UpdateThread(ctx, thread); err != nil {
		s.logger.Errorf("Failed to update like count: %v", err)
		return nil, status.Error(codes.Internal, "Failed to update like count")
	}

	s.logger.Infof("Thread liked successfully: thread_id=%d, user_id=%d", threadID, userID)
	return &proto.LikeThreadResponse{
		Success: true,
	}, nil
}

func (s *ThreadsService) UnlikeThread(ctx context.Context, req *proto.UnlikeThreadRequest) (*proto.UnlikeThreadResponse, error) {
	s.logger.Debug("Unliking Thread...")

	if req.UserId == "" || req.ThreadId == "" {
		s.logger.Error("Missing required fields in UnlikeThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and thread ID are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	exists, err := s.repo.CheckLikeExists(ctx, userID, threadID)
	if err != nil {
		s.logger.Errorf("Failed to check like existence: %v", err)
		return nil, status.Error(codes.Internal, "Failed to check like existence")
	}
	if !exists {
		s.logger.Info("User has not liked this thread")
		return &proto.UnlikeThreadResponse{Success: false}, nil
	}

	if err := s.repo.DeleteLike(ctx, userID, threadID); err != nil {
		s.logger.Errorf("Failed to delete like: %v", err)
		return nil, status.Error(codes.Internal, "Failed to delete like")
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	if thread.LikeCount > 0 {
		thread.LikeCount--
		if err := s.repo.UpdateThread(ctx, thread); err != nil {
			s.logger.Errorf("Failed to update like count: %v", err)
			return nil, status.Error(codes.Internal, "Failed to update like count")
		}
	}

	s.logger.Infof("Thread unliked successfully: thread_id=%d, user_id=%d", threadID, userID)
	return &proto.UnlikeThreadResponse{
		Success: true,
	}, nil
}

func (s *ThreadsService) BookmarkThread(ctx context.Context, req *proto.BookmarkThreadRequest) (*proto.BookmarkThreadResponse, error) {
	s.logger.Debug("Bookmarking Thread...")

	if req.UserId == "" || req.ThreadId == "" {
		s.logger.Error("Missing required fields in BookmarkThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and thread ID are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	exists, err := s.repo.CheckBookmarkExists(ctx, userID, threadID)
	if err != nil {
		s.logger.Errorf("Failed to check bookmark existence: %v", err)
		return nil, status.Error(codes.Internal, "Failed to check bookmark existence")
	}
	if exists {
		s.logger.Info("User has already bookmarked this thread")
		return &proto.BookmarkThreadResponse{Success: false}, nil
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	bookmark := &model.Bookmark{
		UserID:   userID,
		ThreadID: threadID,
	}
	if err := s.repo.CreateBookmark(ctx, bookmark); err != nil {
		s.logger.Errorf("Failed to create bookmark: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create bookmark")
	}

	thread.BookmarkCount++
	if err := s.repo.UpdateThread(ctx, thread); err != nil {
		s.logger.Errorf("Failed to update bookmark count: %v", err)
		return nil, status.Error(codes.Internal, "Failed to update bookmark count")
	}

	s.logger.Infof("Thread bookmarked successfully: thread_id=%d, user_id=%d", threadID, userID)
	return &proto.BookmarkThreadResponse{
		Success: true,
	}, nil
}

func (s *ThreadsService) UnbookmarkThread(ctx context.Context, req *proto.UnbookmarkThreadRequest) (*proto.UnbookmarkThreadResponse, error) {
	s.logger.Debug("Unbookmarking Thread...")

	if req.UserId == "" || req.ThreadId == "" {
		s.logger.Error("Missing required fields in UnbookmarkThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and thread ID are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	exists, err := s.repo.CheckBookmarkExists(ctx, userID, threadID)
	if err != nil {
		s.logger.Errorf("Failed to check bookmark existence: %v", err)
		return nil, status.Error(codes.Internal, "Failed to check bookmark existence")
	}
	if !exists {
		s.logger.Info("User has not bookmarked this thread")
		return &proto.UnbookmarkThreadResponse{Success: false}, nil
	}

	if err := s.repo.DeleteBookmark(ctx, userID, threadID); err != nil {
		s.logger.Errorf("Failed to delete bookmark: %v", err)
		return nil, status.Error(codes.Internal, "Failed to delete bookmark")
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	if thread.BookmarkCount > 0 {
		thread.BookmarkCount--
		if err := s.repo.UpdateThread(ctx, thread); err != nil {
			s.logger.Errorf("Failed to update bookmark count: %v", err)
			return nil, status.Error(codes.Internal, "Failed to update bookmark count")
		}
	}

	s.logger.Infof("Thread unbookmarked successfully: thread_id=%d, user_id=%d", threadID, userID)
	return &proto.UnbookmarkThreadResponse{
		Success: true,
	}, nil
}

func (s *ThreadsService) DeleteThread(ctx context.Context, req *proto.DeleteThreadRequest) (*proto.DeleteThreadResponse, error) {
	s.logger.Debug("Deleting Thread...")

	if req.UserId == "" || req.ThreadId == "" {
		s.logger.Error("Missing required fields in DeleteThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and thread ID are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	if thread.UserID != userID {
		s.logger.Errorf("User %d is not authorized to delete thread %d", userID, threadID)
		return nil, status.Error(codes.PermissionDenied, "Not authorized to delete this thread")
	}

	if err := s.repo.DeleteThread(ctx, threadID); err != nil {
		s.logger.Errorf("Failed to delete thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to delete thread")
	}

	s.logger.Infof("Thread deleted successfully: thread_id=%d", threadID)
	return &proto.DeleteThreadResponse{
		Success: true,
	}, nil
}

func (s *ThreadsService) PinThread(ctx context.Context, req *proto.PinThreadRequest) (*proto.PinThreadResponse, error) {
	s.logger.Debug("Pinning Thread...")

	if req.UserId == "" || req.ThreadId == "" {
		s.logger.Error("Missing required fields in PinThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and thread ID are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	if thread.UserID != userID {
		s.logger.Errorf("User %d is not authorized to pin thread %d", userID, threadID)
		return nil, status.Error(codes.PermissionDenied, "Not authorized to pin this thread")
	}

	thread.IsPinned = true
	if err := s.repo.UpdateThread(ctx, thread); err != nil {
		s.logger.Errorf("Failed to pin thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to pin thread")
	}

	s.logger.Infof("Thread pinned successfully: thread_id=%d", threadID)
	return &proto.PinThreadResponse{
		Success: true,
	}, nil
}

func (s *ThreadsService) UnpinThread(ctx context.Context, req *proto.UnpinThreadRequest) (*proto.UnpinThreadResponse, error) {
	s.logger.Debug("Unpinning Thread...")

	if req.UserId == "" || req.ThreadId == "" {
		s.logger.Error("Missing required fields in UnpinThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID and thread ID are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	if thread.UserID != userID {
		s.logger.Errorf("User %d is not authorized to unpin thread %d", userID, threadID)
		return nil, status.Error(codes.PermissionDenied, "Not authorized to unpin this thread")
	}

	thread.IsPinned = false
	if err := s.repo.UpdateThread(ctx, thread); err != nil {
		s.logger.Errorf("Failed to unpin thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to unpin thread")
	}

	s.logger.Infof("Thread unpinned successfully: thread_id=%d", threadID)
	return &proto.UnpinThreadResponse{
		Success: true,
	}, nil
}

func (s *ThreadsService) SendThreadInMessage(ctx context.Context, req *proto.SendThreadInMessageRequest) (*proto.SendThreadInMessageResponse, error) {
	s.logger.Debug("Sending Thread in Message...")

	if req.UserId == "" || req.ThreadId == "" || req.RecipientId == "" {
		s.logger.Error("Missing required fields in SendThreadInMessageRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID, thread ID, and recipient ID are required")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	_, err = s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Errorf("Thread not found: %d", threadID)
			return nil, status.Error(codes.NotFound, "Thread not found")
		}
		s.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	type MessageEvent struct {
		SenderID    string `json:"sender_id"`
		ThreadID    string `json:"thread_id"`
		RecipientID string `json:"recipient_id"`
	}
	event := MessageEvent{
		SenderID:    req.UserId,
		ThreadID:    req.ThreadId,
		RecipientID: req.RecipientId,
	}
	if err := s.rabbitMQ.Publish(event); err != nil {
		s.logger.Errorf("Failed to publish send thread event to RabbitMQ: %v", err)
		return nil, status.Error(codes.Internal, "Failed to send thread in message")
	}

	s.logger.Infof("Thread sent in message successfully: thread_id=%d", threadID)
	return &proto.SendThreadInMessageResponse{
		Success: true,
	}, nil
}

// Helper Functions

func joinCategories(categories []string) string {
	return strings.Join(categories, ",")
}

func joinOptions(options []string) string {
	data, _ := json.Marshal(options)
	return string(data)
}

func joinVotes(votes []int) string {
	data, _ := json.Marshal(votes)
	return string(data)
}

func mapFileType(fileType proto.FileType) model.FileTypeEnum {
	switch fileType {
	case proto.FileType_IMAGE:
		return model.FileTypeEnumImage
	case proto.FileType_GIF:
		return model.FileTypeEnumGIF
	case proto.FileType_VIDEO:
		return model.FileTypeEnumVideo
	default:
		return model.FileTypeEnumImage
	}
}

func mapFileTypeToProto(fileType model.FileTypeEnum) proto.FileType {
	switch fileType {
	case model.FileTypeEnumImage:
		return proto.FileType_IMAGE
	case model.FileTypeEnumGIF:
		return proto.FileType_GIF
	case model.FileTypeEnumVideo:
		return proto.FileType_VIDEO
	default:
		return proto.FileType_IMAGE
	}
}

func splitCategories(categories string) []string {
	if categories == "" {
		return nil
	}
	return strings.Split(categories, ",")
}
