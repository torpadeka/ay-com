package service

import (
	"context"
	"net/url"
	"path/filepath"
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

func (s *ThreadsService) GetFileTypeFromURL(fileURL string) (model.FileTypeEnum, error) {
	// Extract the file extension from the URL
	ext := strings.ToLower(filepath.Ext(fileURL))
	if ext == "" {
		return "", status.Error(codes.InvalidArgument, "File URL has no extension")
	}

	// Remove the leading dot from the extension (e.g., ".png" -> "png")
	ext = strings.TrimPrefix(ext, ".")

	// Map extensions to FileTypeEnum
	switch ext {
	case "jpg", "jpeg", "png":
		return model.FileTypeEnumImage, nil
	case "gif":
		return model.FileTypeEnumGIF, nil
	case "mp4", "webm", "ogg":
		return model.FileTypeEnumVideo, nil
	default:
		return "", status.Error(codes.InvalidArgument, "Unsupported file type")
	}
}

func (s *ThreadsService) mapThreadToProto(ctx context.Context, thread *model.Thread, userID int) *proto.Thread {
	s.logger.Debugf("Mapping thread to proto: %+v", thread)

	userIDStr := strconv.Itoa(thread.UserID)
	if thread.UserID == 0 {
		s.logger.Errorf("Thread %d has invalid UserID: %d", thread.ID, thread.UserID)
		userIDStr = ""
	}

	createdAt := thread.CreatedAt.Format(time.RFC3339)
	if thread.CreatedAt.IsZero() {
		s.logger.Errorf("Thread %d has invalid CreatedAt: %v", thread.ID, thread.CreatedAt)
		createdAt = time.Now().Format(time.RFC3339)
	}

	var communityID string
	if thread.CommunityID != nil {
		communityID = strconv.Itoa(*thread.CommunityID)
	}

	var scheduledAt string
	if thread.ScheduledAt != nil {
		scheduledAt = thread.ScheduledAt.Format(time.RFC3339)
	}

	var replyToThreadID string
	if thread.ReplyToThreadID != nil {
		replyToThreadID = strconv.Itoa(*thread.ReplyToThreadID)
	}

	var repostOfThreadID string
	if thread.RepostOfThreadID != nil {
		repostOfThreadID = strconv.Itoa(*thread.RepostOfThreadID)
	}

	var poll *proto.Poll
	if thread.Poll != nil {
		poll = &proto.Poll{
			Id:       strconv.Itoa(int(thread.Poll.ID)),
			Question: thread.Poll.Question,
		}
		options := make([]*proto.PollOption, len(thread.Poll.Options))
		for i, opt := range thread.Poll.Options {
			options[i] = &proto.PollOption{
				Id:   strconv.Itoa(int(opt.ID)),
				Text: opt.OptionText,
			}
		}
		poll.Options = options
	}

	fileUrls := make([]string, 0, len(thread.Files))
	for _, file := range thread.Files {
		fileUrls = append(fileUrls, file.FileURL)
	}

	categoryIDs := make([]string, 0, len(thread.Categories))
	for _, cat := range thread.Categories {
		categoryIDs = append(categoryIDs, strconv.Itoa(cat.ID))
	}

	var protoReplyPolicy proto.ReplyPolicy
	switch thread.ReplyPolicy {
	case model.ReplyPolicyEnumEveryone:
		protoReplyPolicy = proto.ReplyPolicy_EVERYONE
	case model.ReplyPolicyEnumAccountsYouFollow:
		protoReplyPolicy = proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW
	case model.ReplyPolicyEnumVerifiedAccounts:
		protoReplyPolicy = proto.ReplyPolicy_VERIFIED_ACCOUNTS
	case model.ReplyPolicyEnumOnlyMentioned:
		protoReplyPolicy = proto.ReplyPolicy_ONLY_MENTIONED
	default:
		protoReplyPolicy = proto.ReplyPolicy_EVERYONE
	}

	isLiked := false
	if userID != 0 {
		exists, err := s.repo.CheckLikeExists(ctx, userID, int(thread.ID))
		if err != nil {
			s.logger.Errorf("Failed to check like for thread %d and user %d: %v", thread.ID, userID, err)
		} else {
			isLiked = exists
		}
	}

	isBookmarked := false
	if userID != 0 {
		exists, err := s.repo.CheckBookmarkExists(ctx, userID, int(thread.ID))
		if err != nil {
			s.logger.Errorf("Failed to check bookmark for thread %d and user %d: %v", thread.ID, userID, err)
		} else {
			isBookmarked = exists
		}
	}

	isReplied := false
	if userID != 0 {
		exists, err := s.repo.CheckReplyExists(ctx, userID, int(thread.ID))
		if err != nil {
			s.logger.Errorf("Failed to check reply for thread %d and user %d: %v", thread.ID, userID, err)
		} else {
			isReplied = exists
		}
	}

	isReposted := false
	if userID != 0 {
		exists, err := s.repo.CheckRepostExists(ctx, userID, int(thread.ID))
		if err != nil {
			s.logger.Errorf("Failed to check repost for thread %d and user %d: %v", thread.ID, userID, err)
		} else {
			isReposted = exists
		}
	}

	// Fetch hashtags
	hashtags, err := s.repo.GetHashtagsByThreadID(ctx, int(thread.ID))
	if err != nil {
		s.logger.Errorf("Failed to fetch hashtags for thread %d: %v", thread.ID, err)
	}
	hashtagStrings := make([]string, len(hashtags))
	for i, hashtag := range hashtags {
		hashtagStrings[i] = hashtag.Tag
	}

	// Fetch mentions
	mentions, err := s.repo.GetMentionsByThreadID(ctx, int(thread.ID))
	if err != nil {
		s.logger.Errorf("Failed to fetch mentions for thread %d: %v", thread.ID, err)
	}
	mentionUserIDs := make([]string, len(mentions))
	for i, mention := range mentions {
		mentionUserIDs[i] = strconv.Itoa(mention.UserID)
	}

	return &proto.Thread{
		Id:               strconv.Itoa(int(thread.ID)),
		UserId:           userIDStr,
		CommunityId:      communityID,
		Content:          thread.Content,
		Poll:             poll,
		FileUrls:         fileUrls,
		CreatedAt:        createdAt,
		ScheduledAt:      scheduledAt,
		IsAdvertisement:  thread.IsAdvertisement,
		ReplyToThreadId:  replyToThreadID,
		RepostOfThreadId: repostOfThreadID,
		RepostText:       thread.RepostText,
		Categories:       categoryIDs,
		ReplyPolicy:      protoReplyPolicy,
		LikeCount:        int32(thread.LikeCount),
		RepostCount:      int32(thread.RepostCount),
		ReplyCount:       int32(thread.ReplyCount),
		IsPinned:         thread.IsPinned,
		IsLiked:          isLiked,
		IsBookmarked:     isBookmarked,
		IsReplied:        isReplied,
		IsReposted:       isReposted,
		BookmarkCount:    int32(thread.BookmarkCount),
		Hashtags:         hashtagStrings,
		Mentions:         mentionUserIDs,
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
	s.logger.Debugf("Received CreateThreadRequest: %+v", req)
	s.logger.Debugf("Raw reply_policy: %v", req.ReplyPolicy)

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	var replyPolicy model.ReplyPolicyEnum
	switch req.ReplyPolicy {
	case proto.ReplyPolicy_EVERYONE:
		replyPolicy = model.ReplyPolicyEnumEveryone
	case proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW:
		replyPolicy = model.ReplyPolicyEnumAccountsYouFollow
	case proto.ReplyPolicy_VERIFIED_ACCOUNTS:
		replyPolicy = model.ReplyPolicyEnumVerifiedAccounts
	case proto.ReplyPolicy_ONLY_MENTIONED:
		replyPolicy = model.ReplyPolicyEnumOnlyMentioned
	default:
		replyPolicy = model.ReplyPolicyEnumEveryone
		s.logger.Debugf("Invalid reply_policy, defaulting to: %q", replyPolicy)
	}
	s.logger.Debugf("Mapped reply_policy to: %q", replyPolicy)

	var communityID *int
	if req.CommunityId != "" {
		cid, err := strconv.Atoi(req.CommunityId)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "Invalid community ID")
		}
		communityID = &cid
	}

	var scheduledAt *time.Time
	if req.ScheduledAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ScheduledAt)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "Invalid scheduled_at format")
		}
		scheduledAt = &t
	}

	var categories []model.Category
	if len(req.CategoryIds) > 0 {
		for _, catID := range req.CategoryIds {
			category, err := s.repo.GetCategoryByID(ctx, int(catID))
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					return nil, status.Error(codes.NotFound, "Category not found")
				}
				return nil, status.Error(codes.Internal, "Failed to fetch category")
			}
			categories = append(categories, *category)
		}
	}

	var cleanedOptions []string
	if req.Poll != nil {
		if req.Poll.Question == "" {
			return nil, status.Error(codes.InvalidArgument, "Poll question is required")
		}
		if len(req.Poll.Options) < 2 {
			return nil, status.Error(codes.InvalidArgument, "At least 2 poll options are required")
		}
		for _, opt := range req.Poll.Options {
			trimmedOpt := strings.TrimSpace(opt.Text)
			if trimmedOpt != "" {
				cleanedOptions = append(cleanedOptions, trimmedOpt)
			}
		}
		if len(cleanedOptions) < 2 {
			return nil, status.Error(codes.InvalidArgument, "At least 2 non-empty poll options are required")
		}
	}

	thread := &model.Thread{
		UserID:      userID,
		Content:     req.Content,
		CommunityID: communityID,
		ReplyPolicy: replyPolicy,
		ScheduledAt: scheduledAt,
		Categories:  categories,
		ReplyCount:  0,
	}

	// Create the thread first to get the thread ID
	id, err := s.repo.CreateThread(ctx, thread)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to create thread: "+err.Error())
	}

	// Handle hashtags
	for _, tag := range req.Hashtags {
		if tag == "" {
			continue
		}
		hashtag, err := s.repo.CreateHashtag(ctx, tag)
		if err != nil {
			s.logger.Errorf("Failed to create hashtag %s: %v", tag, err)
			return nil, status.Error(codes.Internal, "Failed to create hashtag")
		}
		if err := s.repo.AssociateHashtagWithThread(ctx, id, hashtag.ID); err != nil {
			s.logger.Errorf("Failed to associate hashtag %s with thread %d: %v", tag, id, err)
			return nil, status.Error(codes.Internal, "Failed to associate hashtag with thread")
		}
	}

	// Handle mentions
	for _, mentionUserIDStr := range req.Mentions {
		mentionUserID, err := strconv.Atoi(mentionUserIDStr)
		if err != nil {
			s.logger.Errorf("Invalid user ID in mentions: %s", mentionUserIDStr)
			return nil, status.Error(codes.InvalidArgument, "Invalid user ID in mentions")
		}
		mention := &model.Mention{
			ThreadID: id,
			UserID:   mentionUserID,
		}
		if err := s.repo.CreateMention(ctx, mention); err != nil {
			s.logger.Errorf("Failed to create mention for user %d in thread %d: %v", mentionUserID, id, err)
			return nil, status.Error(codes.Internal, "Failed to create mention")
		}
	}

	// Handle poll if present
	if req.Poll != nil {
		poll := &model.Poll{
			ThreadID: id,
			Question: req.Poll.Question,
		}
		if err := s.repo.CreatePoll(ctx, poll); err != nil {
			return nil, status.Error(codes.InvalidArgument, "Failed to create poll")
		}

		// Populate poll options with database-assigned IDs
		req.Poll.Options = make([]*proto.PollOption, len(cleanedOptions))
		for i, optionText := range cleanedOptions {
			pollOption := &model.PollOption{
				PollID:     int(poll.ID),
				OptionText: optionText,
			}
			if err := s.repo.CreatePollOption(ctx, pollOption); err != nil {
				return nil, status.Error(codes.InvalidArgument, "Failed to create poll option")
			}
			req.Poll.Options[i] = &proto.PollOption{
				Id:   strconv.Itoa(int(pollOption.ID)),
				Text: optionText,
			}
		}
		req.Poll.Id = strconv.Itoa(int(poll.ID))
	}

	// Handle files
	for i, fileURL := range req.FileUrls {
		if _, err := url.ParseRequestURI(fileURL); err != nil {
			s.logger.Errorf("Invalid file URL: %s", fileURL)
			return nil, status.Error(codes.InvalidArgument, "Invalid file URL")
		}

		fileType, err := s.GetFileTypeFromURL(fileURL)
		if err != nil {
			s.logger.Errorf("Failed to determine file type for URL %s: %v", fileURL, err)
			return nil, err
		}

		fileModel := &model.File{
			ThreadID:   id,
			FileURL:    fileURL,
			FileType:   fileType,
			OrderIndex: i,
		}
		if err := s.repo.CreateFile(ctx, fileModel); err != nil {
			s.logger.Errorf("Failed to create file for thread: %v", err)
			return nil, status.Error(codes.Internal, "Failed to create file for thread")
		}
	}

	return &proto.CreateThreadResponse{ThreadId: strconv.Itoa(id)}, nil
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

	var replyPolicy model.ReplyPolicyEnum
	switch req.ReplyPolicy {
	case proto.ReplyPolicy_EVERYONE:
		replyPolicy = model.ReplyPolicyEnumEveryone
	case proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW:
		replyPolicy = model.ReplyPolicyEnumAccountsYouFollow
	case proto.ReplyPolicy_VERIFIED_ACCOUNTS:
		replyPolicy = model.ReplyPolicyEnumVerifiedAccounts
	case proto.ReplyPolicy_ONLY_MENTIONED:
		replyPolicy = model.ReplyPolicyEnumOnlyMentioned
	default:
		replyPolicy = parentThread.ReplyPolicy // Inherit from parent if not specified
		s.logger.Debugf("No reply_policy specified, inheriting from parent: %q", replyPolicy)
	}

	// Use the parent thread's community_id if not specified
	var communityID *int
	if req.CommunityId != "" {
		cid, err := strconv.Atoi(req.CommunityId)
		if err != nil {
			s.logger.Errorf("Invalid community ID: %s", req.CommunityId)
			return nil, status.Error(codes.InvalidArgument, "Invalid community ID")
		}
		communityID = &cid
	} else {
		communityID = parentThread.CommunityID
	}

	var categories []model.Category
	if len(req.CategoryIds) > 0 {
		for _, catID := range req.CategoryIds {
			category, err := s.repo.GetCategoryByID(ctx, int(catID))
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					return nil, status.Error(codes.NotFound, "Category not found")
				}
				return nil, status.Error(codes.Internal, "Failed to fetch category")
			}
			categories = append(categories, *category)
		}
	}

	replyThread := &model.Thread{
		UserID:          userID,
		Content:         req.Content,
		ReplyToThreadID: &parentThreadID,
		ReplyPolicy:     replyPolicy,
		CommunityID:     communityID,
		Categories:      categories,
		ReplyCount:      0,
	}

	// Create the reply thread
	replyThreadID, err := s.repo.CreateThread(ctx, replyThread)
	if err != nil {
		s.logger.Errorf("Failed to create reply thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create reply thread")
	}

	// Handle hashtags
	for _, tag := range req.Hashtags {
		if tag == "" {
			continue
		}
		hashtag, err := s.repo.CreateHashtag(ctx, tag)
		if err != nil {
			s.logger.Errorf("Failed to create hashtag %s: %v", tag, err)
			return nil, status.Error(codes.Internal, "Failed to create hashtag")
		}
		if err := s.repo.AssociateHashtagWithThread(ctx, replyThreadID, hashtag.ID); err != nil {
			s.logger.Errorf("Failed to associate hashtag %s with thread %d: %v", tag, replyThreadID, err)
			return nil, status.Error(codes.Internal, "Failed to associate hashtag with thread")
		}
	}

	// Handle mentions
	for _, mentionUserIDStr := range req.Mentions {
		mentionUserID, err := strconv.Atoi(mentionUserIDStr)
		if err != nil {
			s.logger.Errorf("Invalid user ID in mentions: %s", mentionUserIDStr)
			return nil, status.Error(codes.InvalidArgument, "Invalid user ID in mentions")
		}
		mention := &model.Mention{
			ThreadID: replyThreadID,
			UserID:   mentionUserID,
		}
		if err := s.repo.CreateMention(ctx, mention); err != nil {
			s.logger.Errorf("Failed to create mention for user %d in thread %d: %v", mentionUserID, replyThreadID, err)
			return nil, status.Error(codes.Internal, "Failed to create mention")
		}
	}

	// Handle files
	for i, fileURL := range req.FileUrls {
		if _, err := url.ParseRequestURI(fileURL); err != nil {
			s.logger.Errorf("Invalid file URL: %s", fileURL)
			return nil, status.Error(codes.InvalidArgument, "Invalid file URL")
		}

		fileType, err := s.GetFileTypeFromURL(fileURL)
		if err != nil {
			s.logger.Errorf("Failed to determine file type for URL %s: %v", fileURL, err)
			return nil, err
		}

		fileModel := &model.File{
			ThreadID:   replyThreadID,
			FileURL:    fileURL,
			FileType:   fileType,
			OrderIndex: i,
		}
		if err := s.repo.CreateFile(ctx, fileModel); err != nil {
			s.logger.Errorf("Failed to create file for thread: %v", err)
			return nil, status.Error(codes.Internal, "Failed to create file for thread")
		}
	}

	// Increment ReplyCount of the parent thread
	parentThread.ReplyCount++
	if err := s.repo.UpdateThread(ctx, parentThread); err != nil {
		s.logger.Errorf("Failed to update parent thread reply count: %v", err)
		return nil, status.Error(codes.Internal, "Failed to update parent thread reply count")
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

	var replyPolicy model.ReplyPolicyEnum
	switch req.ReplyPolicy {
	case proto.ReplyPolicy_EVERYONE:
		replyPolicy = model.ReplyPolicyEnumEveryone
	case proto.ReplyPolicy_ACCOUNTS_YOU_FOLLOW:
		replyPolicy = model.ReplyPolicyEnumAccountsYouFollow
	case proto.ReplyPolicy_VERIFIED_ACCOUNTS:
		replyPolicy = model.ReplyPolicyEnumVerifiedAccounts
	case proto.ReplyPolicy_ONLY_MENTIONED:
		replyPolicy = model.ReplyPolicyEnumOnlyMentioned
	default:
		replyPolicy = originalThread.ReplyPolicy // Inherit from original thread if not specified
		s.logger.Debugf("No reply_policy specified, inheriting from original: %q", replyPolicy)
	}

	var communityID *int
	if req.CommunityId != "" {
		cid, err := strconv.Atoi(req.CommunityId)
		if err != nil {
			s.logger.Errorf("Invalid community ID: %s", req.CommunityId)
			return nil, status.Error(codes.InvalidArgument, "Invalid community ID")
		}
		communityID = &cid
	} else {
		communityID = originalThread.CommunityID
	}

	var categories []model.Category
	if len(req.CategoryIds) > 0 {
		for _, catID := range req.CategoryIds {
			category, err := s.repo.GetCategoryByID(ctx, int(catID))
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					return nil, status.Error(codes.NotFound, "Category not found")
				}
				return nil, status.Error(codes.Internal, "Failed to fetch category")
			}
			categories = append(categories, *category)
		}
	} else {
		categories = originalThread.Categories // Inherit categories if not specified
	}

	repostText := ""
	if req.RepostText != nil {
		repostText = *req.RepostText
	}

	repostThread := &model.Thread{
		UserID:           userID,
		Content:          originalThread.Content,
		RepostOfThreadID: &originalThreadID,
		RepostText:       repostText,
		ReplyPolicy:      replyPolicy,
		CommunityID:      communityID,
		Categories:       categories,
		ReplyCount:       0,
	}

	// Create the repost thread
	repostThreadID, err := s.repo.CreateThread(ctx, repostThread)
	if err != nil {
		s.logger.Errorf("Failed to create repost thread: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create repost thread")
	}

	// Handle hashtags
	for _, tag := range req.Hashtags {
		if tag == "" {
			continue
		}
		hashtag, err := s.repo.CreateHashtag(ctx, tag)
		if err != nil {
			s.logger.Errorf("Failed to create hashtag %s: %v", tag, err)
			return nil, status.Error(codes.Internal, "Failed to create hashtag")
		}
		if err := s.repo.AssociateHashtagWithThread(ctx, repostThreadID, hashtag.ID); err != nil {
			s.logger.Errorf("Failed to associate hashtag %s with thread %d: %v", tag, repostThreadID, err)
			return nil, status.Error(codes.Internal, "Failed to associate hashtag with thread")
		}
	}

	// Handle mentions
	for _, mentionUserIDStr := range req.Mentions {
		mentionUserID, err := strconv.Atoi(mentionUserIDStr)
		if err != nil {
			s.logger.Errorf("Invalid user ID in mentions: %s", mentionUserIDStr)
			return nil, status.Error(codes.InvalidArgument, "Invalid user ID in mentions")
		}
		mention := &model.Mention{
			ThreadID: repostThreadID,
			UserID:   mentionUserID,
		}
		if err := s.repo.CreateMention(ctx, mention); err != nil {
			s.logger.Errorf("Failed to create mention for user %d in thread %d: %v", mentionUserID, repostThreadID, err)
			return nil, status.Error(codes.Internal, "Failed to create mention")
		}
	}

	// Handle files
	for i, fileURL := range req.FileUrls {
		if _, err := url.ParseRequestURI(fileURL); err != nil {
			s.logger.Errorf("Invalid file URL: %s", fileURL)
			return nil, status.Error(codes.InvalidArgument, "Invalid file URL")
		}

		fileType, err := s.GetFileTypeFromURL(fileURL)
		if err != nil {
			s.logger.Errorf("Failed to determine file type for URL %s: %v", fileURL, err)
			return nil, err
		}

		fileModel := &model.File{
			ThreadID:   repostThreadID,
			FileURL:    fileURL,
			FileType:   fileType,
			OrderIndex: i,
		}
		if err := s.repo.CreateFile(ctx, fileModel); err != nil {
			s.logger.Errorf("Failed to create file for thread: %v", err)
			return nil, status.Error(codes.Internal, "Failed to create file for thread")
		}
	}

	// Increment repost count of the original thread
	originalThread.RepostCount++
	if err := s.repo.UpdateThread(ctx, originalThread); err != nil {
		s.logger.Errorf("Failed to update repost count: %v", err)
	}

	s.logger.Infof("Repost created successfully: thread_id=%d, original_thread_id=%d", repostThreadID, originalThreadID)
	return &proto.CreateRepostResponse{
		ThreadId: strconv.Itoa(repostThreadID),
	}, nil
}

func (s *ThreadsService) UnrepostThread(ctx context.Context, req *proto.UnrepostThreadRequest) (*proto.UnrepostThreadResponse, error) {
	if req.UserId == "" || req.ThreadId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and thread_id are required")
	}

	// Find the repost thread by the user for the original thread
	repostThread, err := s.repo.GetRepostThreadByOriginalThreadID(ctx, req.ThreadId, req.UserId)
	if err != nil {
		s.logger.Errorf("failed to get repost thread: %v", err)
		return nil, status.Error(codes.Internal, "failed to get repost thread")
	}

	// Optionally, verify the original thread exists
	_, err = s.repo.GetThread(ctx, req.ThreadId, req.UserId)
	if err != nil {
		s.logger.Errorf("failed to get original thread: %v", err)
		return nil, status.Error(codes.Internal, "failed to get original thread")
	}

	// Delete the repost thread
	err = s.repo.DeleteThread(ctx, int(repostThread.ID))
	if err != nil {
		s.logger.Errorf("failed to delete repost thread: %v", err)
		return nil, status.Error(codes.Internal, "failed to delete repost thread")
	}

	// Update the original thread's repost count
	err = s.repo.UpdateRepostCount(ctx, req.ThreadId, -1)
	if err != nil {
		s.logger.Errorf("failed to update repost count for thread %s: %v", req.ThreadId, err)
		// Log but don't fail the request since the repost is already deleted
	}

	return &proto.UnrepostThreadResponse{Success: true}, nil
}

func (s *ThreadsService) GetThread(ctx context.Context, req *proto.GetThreadRequest) (*proto.GetThreadResponse, error) {
	s.logger.Debug("Fetching Thread...")

	if req.UserId == "" {
		s.logger.Error("Missing user ID in GetThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID is required")
	}

	if req.ThreadId == "" {
		s.logger.Error("Missing thread ID in GetThreadRequest")
		return nil, status.Error(codes.InvalidArgument, "Thread ID is required")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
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

	protoThread := s.mapThreadToProto(ctx, thread, userID)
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

	limit := int(req.PageSize)
	var nextPageToken *string
	if req.NextPageToken != "" {
		nextPageToken = &req.NextPageToken
	}

	var communityID *int
	if req.CommunityId != "" {
		cid, err := strconv.Atoi(req.CommunityId)
		if err != nil {
			s.logger.Errorf("Invalid community ID: %s", req.CommunityId)
			return nil, status.Error(codes.InvalidArgument, "Invalid community ID")
		}
		communityID = &cid
	}

	var userIDs []int
	if len(req.UserIds) > 0 {
		userIDs = make([]int, len(req.UserIds))
		for i, uid := range req.UserIds {
			userIDInt, err := strconv.Atoi(uid)
			if err != nil {
				s.logger.Errorf("Invalid user ID in user_ids: %s", uid)
				return nil, status.Error(codes.InvalidArgument, "Invalid user ID in user_ids")
			}
			userIDs[i] = userIDInt
		}
	}

	var categoryIDs []int
	if len(req.Categories) > 0 {
		categoryIDs = make([]int, len(req.Categories))
		for i, catID := range req.Categories {
			catIDInt, err := strconv.Atoi(catID)
			if err != nil {
				s.logger.Errorf("Invalid category ID: %s", catID)
				return nil, status.Error(codes.InvalidArgument, "Invalid category ID")
			}
			categoryIDs[i] = catIDInt
		}
	}

	// Safely handle GetPinnedFirst
	getPinnedFirst := false
	if req.GetPinnedFirst != nil {
		getPinnedFirst = *req.GetPinnedFirst
	}

	threads, nextToken, err := s.repo.GetThreads(ctx, &userID, communityID, nextPageToken, limit, req.SortBy, req.SortOrder, userIDs, req.SearchQuery, categoryIDs, getPinnedFirst)
	if err != nil {
		s.logger.Errorf("Failed to fetch threads: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch threads")
	}

	protoThreads := make([]*proto.Thread, len(threads))
	for i, thread := range threads {
		protoThread := s.mapThreadToProto(ctx, &thread, userID)

		if thread.Poll != nil {
			poll := protoThread.Poll
			if poll != nil {
				totalVotes := 0
				optionVotes := make(map[int]int)
				for _, option := range thread.Poll.Options {
					voteCount, err := s.repo.GetPollOptionVoteCount(ctx, int(option.ID))
					if err != nil {
						s.logger.Errorf("Failed to get vote count for poll option %d: %v", option.ID, err)
						continue
					}
					optionVotes[int(option.ID)] = voteCount
					totalVotes += voteCount
				}

				if totalVotes > 0 {
					percentages := make([]float32, len(poll.Options))
					for j, option := range thread.Poll.Options {
						voteCount := optionVotes[int(option.ID)]
						percentage := (float32(voteCount) / float32(totalVotes)) * 100
						percentages[j] = percentage
					}
					poll.Percentages = percentages
				}

				userVotes := make([]bool, len(poll.Options))
				if userID != 0 {
					votedOptionID, err := s.repo.GetUserPollVote(ctx, userID, int(thread.Poll.ID))
					if err == nil && votedOptionID != 0 {
						for j, option := range thread.Poll.Options {
							if int(option.ID) == votedOptionID {
								userVotes[j] = true
								break
							}
						}
					}
				}
				poll.UserVotes = userVotes
			}
		}

		protoThreads[i] = protoThread
	}

	s.logger.Infof("Threads fetched successfully: count=%d", len(threads))
	return &proto.GetThreadsResponse{
		Threads:       protoThreads,
		NextPageToken: nextToken,
	}, nil
}
func (s *ThreadsService) GetReplies(ctx context.Context, req *proto.GetRepliesRequest) (*proto.GetRepliesResponse, error) {
	s.logger.Debug("Fetching Replies...")

	if req.ThreadId == "" {
		s.logger.Error("Missing thread ID in GetRepliesRequest")
		return nil, status.Error(codes.InvalidArgument, "Thread ID is required")
	}

	if req.UserId == "" {
		s.logger.Error("Missing user ID in GetRepliesRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID is required")
	}

	threadID, err := strconv.Atoi(req.ThreadId)
	if err != nil {
		s.logger.Errorf("Invalid thread ID: %s", req.ThreadId)
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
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

	// No need for validation here; repository already filters invalid threads
	protoReplies := make([]*proto.Thread, len(replies))
	for i, reply := range replies {
		protoReplies[i] = s.mapThreadToProto(ctx, &reply, userID)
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

	fileURLs := make([]string, len(files))
	for i, file := range files {
		fileURLs[i] = file.FileURL
	}

	s.logger.Infof("Thread media fetched successfully: thread_id=%d, count=%d", threadID, len(files))
	return &proto.GetThreadMediaResponse{
		FileUrls: fileURLs,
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

	protoThread := s.mapThreadToProto(ctx, thread, userID)

	s.logger.Infof("Thread liked successfully: thread_id=%d, user_id=%d", threadID, userID)
	return &proto.LikeThreadResponse{
		Thread:  protoThread,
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

	protoThread := s.mapThreadToProto(ctx, thread, userID)

	s.logger.Infof("Thread unliked successfully: thread_id=%d, user_id=%d", threadID, userID)
	return &proto.UnlikeThreadResponse{
		Thread:  protoThread,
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

	bookmark := &model.Bookmark{
		UserID:   userID,
		ThreadID: threadID,
	}
	if err := s.repo.CreateBookmark(ctx, bookmark); err != nil {
		s.logger.Errorf("Failed to create bookmark: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create bookmark")
	}

	thread, err := s.repo.GetThreadByID(ctx, threadID)
	if err != nil {
		s.logger.Errorf("Failed to fetch thread %d: %v", threadID, err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	thread.BookmarkCount++
	if err := s.repo.UpdateThread(ctx, thread); err != nil {
		s.logger.Errorf("Failed to update bookmark count: %v", err)
		return nil, status.Error(codes.Internal, "Failed to update bookmark count")
	}

	s.logger.Debugf("Thread fetched successfully: thread_id=%d", thread.ID)

	// Map the thread to proto with updated percentages
	protoThread := s.mapThreadToProto(ctx, thread, userID)

	s.logger.Infof("Thread bookmarked successfully: thread_id=%d, user_id=%d", threadID, userID)
	return &proto.BookmarkThreadResponse{
		Thread:  protoThread,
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
		s.logger.Errorf("Failed to fetch thread %d: %v", threadID, err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	if thread.BookmarkCount > 0 {
		thread.BookmarkCount--
		if err := s.repo.UpdateThread(ctx, thread); err != nil {
			s.logger.Errorf("Failed to update bookmark count: %v", err)
			return nil, status.Error(codes.Internal, "Failed to update bookmark count")
		}
	}

	s.logger.Debugf("Thread fetched successfully: thread_id=%d", thread.ID)

	// Map the thread to proto with updated percentages
	protoThread := s.mapThreadToProto(ctx, thread, userID)

	s.logger.Infof("Thread unbookmarked successfully: thread_id=%d, user_id=%d", threadID, userID)
	return &proto.UnbookmarkThreadResponse{
		Thread:  protoThread,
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
		s.logger.Errorf("User %d is not accepted to delete thread", userID)
		return nil, status.Error(codes.NotFound, "User is not authorized to delete this thread")
	}

	// Check if the thread is a reply and has a parent thread
	if thread.ReplyToThreadID != nil {
		parentThreadID := *thread.ReplyToThreadID
		// Decrease the ReplyCount of the parent thread
		err = s.repo.UpdateReplyCount(ctx, parentThreadID, -1)
		if err != nil {
			s.logger.Errorf("Failed to update parent thread reply count (thread_id=%d): %v", parentThreadID, err)
			// Log the error but don't fail the request since the thread deletion should proceed
		}
	}

	// Perform the soft-deletion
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

func (s *ThreadsService) CastPollVote(ctx context.Context, req *proto.CastPollVoteRequest) (*proto.CastPollVoteResponse, error) {
	s.logger.Debug("Casting poll vote...")

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}
	pollID, err := strconv.Atoi(req.PollId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid poll ID")
	}
	pollOptionID, err := strconv.Atoi(req.PollOptionId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid poll option ID")
	}

	// Validate poll exists
	poll, err := s.repo.GetPollByID(ctx, pollID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "Poll not found")
		}
		return nil, status.Error(codes.Internal, "Failed to fetch poll")
	}

	// Validate poll option exists and belongs to the poll
	_, err = s.repo.GetPollOptionByID(ctx, pollOptionID, pollID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "Poll option not found")
		}
		return nil, status.Error(codes.Internal, "Failed to fetch poll option")
	}

	// Update or create the poll vote
	if err := s.repo.UpdatePollVote(ctx, pollID, userID, pollOptionID); err != nil {
		return nil, status.Error(codes.Internal, "Failed to update or create poll vote: "+err.Error())
	}

	// Increment vote count only if it's a new vote or the option changed
	// (Note: This assumes UpdatePollVote handles the decrement; adjust logic if needed)
	if err := s.repo.IncrementPollOptionVoteCount(ctx, pollOptionID); err != nil {
		return nil, status.Error(codes.Internal, "Failed to update vote count")
	}

	// Fetch the thread to get updated data
	thread, err := s.repo.GetThreadByID(ctx, poll.ThreadID)
	if err != nil {
		s.logger.Errorf("Failed to fetch thread %d: %v", poll.ThreadID, err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread")
	}

	s.logger.Debugf("Thread fetched successfully: thread_id=%d", thread.ID)

	// Map the thread to proto with updated percentages
	protoThread := s.mapThreadToProto(ctx, thread, userID)
	if thread.Poll != nil {
		poll := protoThread.Poll
		if poll != nil {
			totalVotes := 0
			optionVotes := make(map[int]int)
			for _, option := range thread.Poll.Options {
				voteCount, err := s.repo.GetPollOptionVoteCount(ctx, int(option.ID))
				if err != nil {
					s.logger.Errorf("Failed to get vote count for poll option %d: %v", option.ID, err)
					continue
				}
				optionVotes[int(option.ID)] = voteCount
				totalVotes += voteCount
			}

			if totalVotes > 0 {
				percentages := make([]float32, len(poll.Options))
				for j, option := range thread.Poll.Options {
					voteCount := optionVotes[int(option.ID)]
					percentage := (float32(voteCount) / float32(totalVotes)) * 100
					percentages[j] = percentage
				}
				poll.Percentages = percentages
			}

			userVotes := make([]bool, len(poll.Options))
			if userID != 0 {
				votedOptionID, err := s.repo.GetUserPollVote(ctx, userID, int(thread.Poll.ID))
				if err == nil && votedOptionID != 0 {
					for j, option := range thread.Poll.Options {
						if int(option.ID) == votedOptionID {
							userVotes[j] = true
							break
						}
					}
				}
			}
			poll.UserVotes = userVotes
		}
	}

	return &proto.CastPollVoteResponse{Thread: protoThread}, nil
}

func (s *ThreadsService) GetBookmarkedThreads(ctx context.Context, req *proto.GetBookmarkedThreadsRequest) (*proto.GetBookmarkedThreadsResponse, error) {
	s.logger.Debug("Fetching Bookmarked Threads...")

	if req.UserId == "" {
		s.logger.Error("Missing user ID in GetBookmarkedThreadsRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID is required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	limit := int(req.PageSize)
	var nextPageToken *string
	if req.NextPageToken != "" {
		nextPageToken = &req.NextPageToken
	}

	threads, nextToken, err := s.repo.GetBookmarkedThreads(ctx, userID, nextPageToken, limit, req.SortBy, req.SortOrder, req.SearchQuery)
	if err != nil {
		s.logger.Errorf("Failed to fetch bookmarked threads: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch bookmarked threads")
	}

	protoThreads := make([]*proto.Thread, len(threads))
	for i, thread := range threads {
		protoThreads[i] = s.mapThreadToProto(ctx, &thread, userID)
	}

	s.logger.Infof("Bookmarked threads fetched successfully: user_id=%d, count=%d, search_query=%s", userID, len(threads), req.SearchQuery)
	return &proto.GetBookmarkedThreadsResponse{
		Threads:       protoThreads,
		NextPageToken: nextToken,
	}, nil
}

// CreateCategory creates a new category.
func (s *ThreadsService) CreateCategory(ctx context.Context, req *proto.CreateCategoryRequest) (*proto.CreateCategoryResponse, error) {
	category := &model.Category{
		Name:        req.Name,
		Description: req.Description,
	}
	if err := s.repo.CreateCategory(ctx, category); err != nil {
		return nil, status.Error(codes.Internal, "Failed to create category")
	}
	return &proto.CreateCategoryResponse{Id: strconv.Itoa(category.ID)}, nil
}

// GetCategoryByID retrieves a category by its ID.
func (s *ThreadsService) GetCategoryByID(ctx context.Context, req *proto.GetCategoryRequest) (*proto.GetCategoryResponse, error) {
	categoryID, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid category ID")
	}
	category, err := s.repo.GetCategoryByID(ctx, categoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "Category not found")
		}
		return nil, status.Error(codes.Internal, "Failed to fetch category")
	}
	return &proto.GetCategoryResponse{
		Id:          strconv.Itoa(category.ID),
		Name:        category.Name,
		Description: category.Description,
	}, nil
}

// UpdateCategory updates an existing category.
func (s *ThreadsService) UpdateCategory(ctx context.Context, req *proto.UpdateCategoryRequest) (*proto.UpdateCategoryResponse, error) {
	categoryID, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid category ID")
	}
	category, err := s.repo.GetCategoryByID(ctx, categoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "Category not found")
		}
		return nil, status.Error(codes.Internal, "Failed to fetch category")
	}
	category.Name = req.Name
	category.Description = req.Description
	if err := s.repo.UpdateCategory(ctx, category); err != nil {
		return nil, status.Error(codes.Internal, "Failed to update category")
	}
	return &proto.UpdateCategoryResponse{Success: true}, nil
}

// DeleteCategory soft-deletes a category by its ID.
func (s *ThreadsService) DeleteCategory(ctx context.Context, req *proto.DeleteCategoryRequest) (*proto.DeleteCategoryResponse, error) {
	categoryID, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid category ID")
	}
	if err := s.repo.DeleteCategory(ctx, categoryID); err != nil {
		return nil, status.Error(codes.Internal, "Failed to delete category")
	}
	return &proto.DeleteCategoryResponse{Success: true}, nil
}

// GetCategories retrieves all non-deleted categories.
func (s *ThreadsService) GetCategories(ctx context.Context, req *proto.GetCategoriesRequest) (*proto.GetCategoriesResponse, error) {
	categories, err := s.repo.GetCategories(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to fetch categories")
	}
	var categoryResponses []*proto.Category
	for _, category := range categories {
		categoryResponses = append(categoryResponses, &proto.Category{
			Id:          strconv.Itoa(category.ID),
			Name:        category.Name,
			Description: category.Description,
		})
	}
	return &proto.GetCategoriesResponse{Categories: categoryResponses}, nil
}

func (s *ThreadsService) GetTrendingHashtags(ctx context.Context, req *proto.GetTrendingHashtagsRequest) (*proto.GetTrendingHashtagsResponse, error) {
	s.logger.Debug("Fetching trending hashtags...")

	limit := int(req.Limit)
	if limit <= 0 { // Cap at 5 as per requirement
		limit = 5
	}

	hashtagTrends, err := s.repo.GetTrendingHashtags(ctx, limit)
	if err != nil {
		s.logger.Errorf("Failed to fetch trending hashtags: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch trending hashtags")
	}

	protoHashtagTrends := make([]*proto.HashtagTrend, len(hashtagTrends))
	for i, trend := range hashtagTrends {
		protoHashtagTrends[i] = &proto.HashtagTrend{
			Hashtag:     trend.Hashtag,
			ThreadCount: int32(trend.ThreadCount),
		}
	}

	s.logger.Infof("Trending hashtags fetched successfully: count=%d", len(protoHashtagTrends))
	return &proto.GetTrendingHashtagsResponse{HashtagTrends: protoHashtagTrends}, nil
}

func (s *ThreadsService) GetReplyThreads(ctx context.Context, req *proto.GetReplyThreadsRequest) (*proto.GetReplyThreadsResponse, error) {
	s.logger.Debug("Fetching Reply Threads...")

	if req.UserId == "" {
		s.logger.Error("Missing user ID in GetReplyThreadsRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID is required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	limit := int(req.PageSize)
	var nextPageToken *string
	if req.NextPageToken != "" {
		nextPageToken = &req.NextPageToken
	}

	// Safely handle GetPinnedFirst
	getPinnedFirst := false
	if req.GetPinnedFirst != nil {
		getPinnedFirst = *req.GetPinnedFirst
	}

	threads, nextToken, err := s.repo.GetReplyThreads(ctx, userID, nextPageToken, limit, req.SortBy, req.SortOrder, getPinnedFirst)
	if err != nil {
		s.logger.Errorf("Failed to fetch reply threads: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch reply threads")
	}

	protoThreads := make([]*proto.Thread, len(threads))
	for i, thread := range threads {
		protoThreads[i] = s.mapThreadToProto(ctx, &thread, userID)
	}

	s.logger.Infof("Reply threads fetched successfully: user_id=%d, count=%d", userID, len(threads))
	return &proto.GetReplyThreadsResponse{
		Threads:       protoThreads,
		NextPageToken: nextToken,
	}, nil
}

func (s *ThreadsService) GetLikedThreads(ctx context.Context, req *proto.GetLikedThreadsRequest) (*proto.GetLikedThreadsResponse, error) {
	s.logger.Debug("Fetching Liked Threads...")

	if req.UserId == "" {
		s.logger.Error("Missing user ID in GetLikedThreadsRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID is required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	limit := int(req.PageSize)
	var nextPageToken *string
	if req.NextPageToken != "" {
		nextPageToken = &req.NextPageToken
	}

	threads, nextToken, err := s.repo.GetLikedThreads(ctx, userID, nextPageToken, limit, req.SortBy, req.SortOrder)
	if err != nil {
		s.logger.Errorf("Failed to fetch liked threads: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch liked threads")
	}

	protoThreads := make([]*proto.Thread, len(threads))
	for i, thread := range threads {
		protoThreads[i] = s.mapThreadToProto(ctx, &thread, userID)
	}

	s.logger.Infof("Liked threads fetched successfully: user_id=%d, count=%d", userID, len(threads))
	return &proto.GetLikedThreadsResponse{
		Threads:       protoThreads,
		NextPageToken: nextToken,
	}, nil
}

func (s *ThreadsService) GetThreadsByHashtag(ctx context.Context, req *proto.GetThreadsByHashtagRequest) (*proto.GetThreadsByHashtagResponse, error) {
	s.logger.Debug("Fetching threads by hashtag...")

	if req.Hashtag == "" {
		s.logger.Error("Missing hashtag in GetThreadsByHashtagRequest")
		return nil, status.Error(codes.InvalidArgument, "Hashtag is required")
	}

	limit := int(req.PageSize)
	var nextPageToken *string
	if req.NextPageToken != "" {
		nextPageToken = &req.NextPageToken
	}

	threads, nextToken, err := s.repo.GetThreadsByHashtag(ctx, req.Hashtag, nextPageToken, limit)
	if err != nil {
		s.logger.Errorf("Failed to fetch threads by hashtag: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch threads")
	}

	protoThreads := make([]*proto.Thread, len(threads))
	for i, thread := range threads {
		protoThreads[i] = s.mapThreadToProto(ctx, &thread, 0)
	}

	s.logger.Infof("Threads fetched successfully for hashtag: %s, count=%d", req.Hashtag, len(threads))
	return &proto.GetThreadsByHashtagResponse{
		Threads:       protoThreads,
		NextPageToken: nextToken,
	}, nil
}

func (s *ThreadsService) ExploreThreads(ctx context.Context, req *proto.ExploreThreadsRequest) (*proto.ExploreThreadsResponse, error) {
	s.logger.Debug("Fetching Explore Threads...")

	if req.UserId == "" {
		s.logger.Error("Missing user ID in ExploreThreadsRequest")
		return nil, status.Error(codes.InvalidArgument, "User ID is required")
	}

	// Convert string userId to int
	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID format: %v", err)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID format")
	}

	// Convert ExploreTab enum from proto to repository type
	var exploreTab repository.ExploreTab
	switch req.Tab {
	case proto.ExploreTab_TOP:
		exploreTab = repository.TOP
	case proto.ExploreTab_LATEST:
		exploreTab = repository.LATEST
	default:
		s.logger.Errorf("Invalid ExploreTab value: %v", req.Tab)
		return nil, status.Error(codes.InvalidArgument, "Invalid tab selection")
	}

	const maxThreads = 20
	threads, err := s.repo.ExploreThreads(ctx, req.UserId, req.SearchQuery, exploreTab)
	if err != nil {
		s.logger.Errorf("Failed to explore threads: %v", err)
		return nil, status.Error(codes.Internal, "Failed to explore threads")
	}

	// Ensure the result is capped at maxThreads (repository already does this, but as a safeguard)
	if len(threads) > maxThreads {
		threads = threads[:maxThreads]
	}

	// Map threads to proto format
	protoThreads := make([]*proto.Thread, len(threads))
	for i, thread := range threads {
		protoThreads[i] = s.mapThreadToProto(ctx, thread, userID)
	}

	s.logger.Infof("Explore threads fetched successfully: user_id=%s, tab=%v, search_query=%s, count=%d", req.UserId, req.Tab, req.SearchQuery, len(threads))
	return &proto.ExploreThreadsResponse{
		Threads: protoThreads,
	}, nil
}
