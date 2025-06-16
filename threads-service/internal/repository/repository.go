package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/torpadeka/ay-com/threads-service/internal/logger"
	"github.com/torpadeka/ay-com/threads-service/internal/model"
	"gorm.io/gorm"
)

// ThreadRepository defines the interface for thread-related database operations.
type ThreadRepository struct {
	db     *gorm.DB
	logger *logger.Logger
}

// NewThreadRepository creates a new ThreadRepository instance.
func NewThreadRepository(db *gorm.DB, logger *logger.Logger) *ThreadRepository {
	return &ThreadRepository{
		db:     db,
		logger: logger,
	}
}

// CreateThread creates a new thread in the database.
func (r *ThreadRepository) CreateThread(ctx context.Context, thread *model.Thread) (int, error) {
	r.logger.Debug("Creating thread in database...")

	if err := r.db.WithContext(ctx).Create(thread).Error; err != nil {
		r.logger.Errorf("Failed to create thread: %v", err)
		return 0, err
	}

	r.logger.Debugf("Thread created successfully: id=%d", thread.ID)
	return int(thread.ID), nil
}

// CreatePoll creates a new poll associated with a thread.
func (r *ThreadRepository) CreatePoll(ctx context.Context, poll *model.Poll) error {
	r.logger.Debugf("Creating poll for thread_id=%d...", poll.ThreadID)

	if err := r.db.WithContext(ctx).Create(poll).Error; err != nil {
		r.logger.Errorf("Failed to create poll: %v", err)
		return err
	}

	r.logger.Debug("Poll created successfully")
	return nil
}

// CreatePollOption creates a new poll option for a poll.
func (r *ThreadRepository) CreatePollOption(ctx context.Context, option *model.PollOption) error {
	r.logger.Debugf("Creating poll option for poll_id=%d...", option.PollID)
	if err := r.db.WithContext(ctx).Create(option).Error; err != nil {
		r.logger.Errorf("Failed to create poll option: %v", err)
		return err
	}
	r.logger.Debug("Poll option created successfully")
	return nil
}

// CreatePollVote creates a new poll vote.
func (r *ThreadRepository) CreatePollVote(ctx context.Context, vote *model.PollVote) error {
	r.logger.Debugf("Creating poll vote for poll_id=%d, user_id=%d...", vote.PollID, vote.UserID)
	if err := r.db.WithContext(ctx).Create(vote).Error; err != nil {
		r.logger.Errorf("Failed to create poll vote: %v", err)
		return err
	}
	r.logger.Debug("Poll vote created successfully")
	return nil
}

// GetPollByID retrieves a poll by its ID.
func (r *ThreadRepository) GetPollByID(ctx context.Context, pollID int) (*model.Poll, error) {
	r.logger.Debugf("Fetching poll by ID: %d...", pollID)

	var poll model.Poll
	if err := r.db.WithContext(ctx).First(&poll, pollID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Debugf("Poll not found: id=%d", pollID)
			return nil, err
		}
		r.logger.Errorf("Failed to fetch poll: %v", err)
		return nil, err
	}

	r.logger.Debugf("Poll fetched successfully: id=%d", poll.ID)
	return &poll, nil
}

// GetPollOptionByID retrieves a poll option by its ID and verifies it belongs to a poll.
func (r *ThreadRepository) GetPollOptionByID(ctx context.Context, pollOptionID, pollID int) (*model.PollOption, error) {
	r.logger.Debugf("Fetching poll option by ID: %d for poll_id=%d...", pollOptionID, pollID)

	var pollOption model.PollOption
	if err := r.db.WithContext(ctx).Where("id = ? AND poll_id = ?", pollOptionID, pollID).First(&pollOption).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Debugf("Poll option not found: id=%d", pollOptionID)
			return nil, err
		}
		r.logger.Errorf("Failed to fetch poll option: %v", err)
		return nil, err
	}

	r.logger.Debugf("Poll option fetched successfully: id=%d", pollOption.ID)
	return &pollOption, nil
}

// CheckPollVoteExists checks if a user has already voted on a poll.
func (r *ThreadRepository) CheckPollVoteExists(ctx context.Context, pollID, userID int) (bool, error) {
	r.logger.Debugf("Checking if vote exists for poll_id=%d, user_id=%d...", pollID, userID)
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.PollVote{}).
		Where("poll_id = ? AND user_id = ?", pollID, userID).
		Count(&count).Error; err != nil {
		r.logger.Errorf("Failed to check poll vote existence: %v", err)
		return false, err
	}
	return count > 0, nil
}

func (r *ThreadRepository) UpdatePollVote(ctx context.Context, pollID, userID, pollOptionID int) error {
	r.logger.Debugf("Updating poll vote for: poll_id=%d, user_id=%d, new_poll_option_id=%d...", pollID, userID, pollOptionID)

	var existingVote model.PollVote
	err := r.db.WithContext(ctx).
		Where("poll_id = ? AND user_id = ? AND deleted_at IS NULL", pollID, userID).
		First(&existingVote).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// If no vote exists, create a new one
			newVote := model.PollVote{
				PollID:       pollID,
				PollOptionID: pollOptionID,
				UserID:       userID,
			}
			if err := r.db.WithContext(ctx).Create(&newVote).Error; err != nil {
				r.logger.Errorf("Failed to create new poll vote: %v", err)
				return err
			}
			r.logger.Debugf("New poll vote created successfully for poll_id=%d, user_id=%d", pollID, userID)
			return nil
		}
		r.logger.Errorf("Failed to check existing poll vote: %v", err)
		return err
	}

	// If a vote exists, update the poll_option_id and adjust vote counts
	oldPollOptionID := existingVote.PollOptionID
	if err := r.db.WithContext(ctx).
		Model(&model.PollVote{}).
		Where("poll_id = ? AND user_id = ? AND deleted_at IS NULL", pollID, userID).
		Update("poll_option_id", pollOptionID).Error; err != nil {
		r.logger.Errorf("Failed to update poll vote: %v", err)
		return err
	}

	// Decrement vote count for the old poll option if it differs
	if oldPollOptionID != pollOptionID {
		if err := r.db.WithContext(ctx).Model(&model.PollOption{}).
			Where("id = ?", oldPollOptionID).
			Update("vote_count", gorm.Expr("vote_count - ?", 1)).Error; err != nil {
			r.logger.Errorf("Failed to decrement old vote count: %v", err)
			return err
		}
	}

	r.logger.Debugf("Poll vote updated successfully for poll_id=%d, user_id=%d", pollID, userID)
	return nil
}

// IncrementPollOptionVoteCount increments the vote count for a poll option.
func (r *ThreadRepository) IncrementPollOptionVoteCount(ctx context.Context, pollOptionID int) error {
	r.logger.Debugf("Incrementing vote count for poll option: id=%d...", pollOptionID)

	if err := r.db.WithContext(ctx).Model(&model.PollOption{}).
		Where("id = ?", pollOptionID).
		Update("vote_count", gorm.Expr("vote_count + ?", 1)).Error; err != nil {
		r.logger.Errorf("Failed to update vote count: %v", err)
		return err
	}

	r.logger.Debugf("Vote count incremented successfully for poll option: id=%d", pollOptionID)
	return nil
}

// CreateFile creates a new file associated with a thread.
func (r *ThreadRepository) CreateFile(ctx context.Context, file *model.File) error {
	r.logger.Debugf("Creating file for thread_id=%d...", file.ThreadID)

	if err := r.db.WithContext(ctx).Create(file).Error; err != nil {
		r.logger.Errorf("Failed to create file: %v", err)
		return err
	}

	r.logger.Debug("File created successfully")
	return nil
}

// CreateHashtag creates a new hashtag or retrieves an existing one.
func (r *ThreadRepository) CreateHashtag(ctx context.Context, tag string) (*model.Hashtag, error) {
	r.logger.Debugf("Creating or fetching hashtag: tag=%s...", tag)

	var hashtag model.Hashtag
	if err := r.db.WithContext(ctx).
		Where("tag = ?", tag).
		FirstOrCreate(&hashtag, model.Hashtag{Tag: tag}).Error; err != nil {
		r.logger.Errorf("Failed to create or fetch hashtag: %v", err)
		return nil, err
	}

	r.logger.Debugf("Hashtag processed successfully: id=%d, tag=%s", hashtag.ID, hashtag.Tag)
	return &hashtag, nil
}

// AssociateHashtagWithThread associates a hashtag with a thread.
func (r *ThreadRepository) AssociateHashtagWithThread(ctx context.Context, threadID, hashtagID int) error {
	r.logger.Debugf("Associating hashtag_id=%d with thread_id=%d...", hashtagID, threadID)

	// GORM's Association method doesn't work directly with many-to-many, so we insert into the junction table
	type ThreadHashtag struct {
		ThreadID  int
		HashtagID int
	}
	threadHashtag := ThreadHashtag{
		ThreadID:  threadID,
		HashtagID: hashtagID,
	}
	if err := r.db.WithContext(ctx).
		Table("thread_hashtags").
		Create(&threadHashtag).Error; err != nil {
		r.logger.Errorf("Failed to associate hashtag with thread: %v", err)
		return err
	}

	r.logger.Debugf("Hashtag associated successfully with thread_id=%d", threadID)
	return nil
}

// CreateMention creates a new mention for a thread.
func (r *ThreadRepository) CreateMention(ctx context.Context, mention *model.Mention) error {
	r.logger.Debugf("Creating mention for thread_id=%d, user_id=%d...", mention.ThreadID, mention.UserID)

	if err := r.db.WithContext(ctx).Create(mention).Error; err != nil {
		r.logger.Errorf("Failed to create mention: %v", err)
		return err
	}

	r.logger.Debugf("Mention created successfully for thread_id=%d", mention.ThreadID)
	return nil
}

// GetThread retrieves a thread by its ID, preloading associated data, and checks user context.
func (r *ThreadRepository) GetThread(ctx context.Context, threadID, userID string) (*model.Thread, error) {
	r.logger.Debugf("Fetching thread by ID: %s for user_id: %s...", threadID, userID)

	var thread model.Thread
	if err := r.db.WithContext(ctx).
		Preload("Poll").
		Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("poll_options.id ASC")
		}).
		Preload("Files").
		Preload("Categories").
		Preload("Hashtags").
		Preload("Mentions").
		Where("id = ? AND deleted_at IS NULL", threadID).
		First(&thread).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Debugf("Thread not found: id=%s", threadID)
			return nil, err
		}
		r.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, err
	}

	r.logger.Debugf("Thread fetched successfully: id=%d", thread.ID)
	return &thread, nil
}

// GetThreadByID retrieves a thread by its ID, preloading associated data.
func (r *ThreadRepository) GetThreadByID(ctx context.Context, threadID int) (*model.Thread, error) {
	r.logger.Debugf("Fetching thread by ID: %d...", threadID)

	var thread model.Thread
	if err := r.db.WithContext(ctx).
		Preload("Poll").
		Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("poll_options.id ASC") // Order by id to ensure consistency
		}).
		Preload("Files").
		Preload("Categories").
		Preload("Hashtags").
		Preload("Mentions").
		First(&thread, threadID).Error; err != nil {
		r.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, err
	}

	r.logger.Debugf("Thread fetched successfully: id=%d", thread.ID)
	return &thread, nil
}

func (r *ThreadRepository) GetThreads(ctx context.Context, userID *int, communityID *int, nextPageToken *string, limit int, sortBy, sortOrder string, userIDs []int, searchQuery string, categoryIDs []int, getPinnedFirst bool) ([]model.Thread, string, error) {
	r.logger.Debug("Fetching threads...")

	query := r.db.WithContext(ctx).Model(&model.Thread{})

	// Apply communityID filter if provided
	if communityID != nil {
		query = query.Where("community_id = ?", *communityID)
	}

	// Apply userIDs filter if provided (multiple users, e.g., for Following tab)
	if len(userIDs) > 0 {
		query = query.Where("user_id IN ?", userIDs)
	} else if userID != nil {
		// If no userIDs provided, use the single userID
		query = query.Where("user_id = ?", *userID)
	}

	// Apply searchQuery filter if provided (for Explore Page)
	if searchQuery != "" {
		query = query.Where("content ILIKE ?", "%"+searchQuery+"%")
	}

	// Apply categoryIDs filter if provided (for Explore Page)
	if len(categoryIDs) > 0 {
		query = query.Joins("JOIN thread_categories ON thread_categories.thread_id = threads.id").
			Where("thread_categories.category_id IN ?", categoryIDs).
			Group("threads.id") // Ensure distinct threads
	}

	// Exclude scheduled threads that aren't ready yet
	query = query.Where("scheduled_at IS NULL OR scheduled_at <= ?", time.Now())

	// Exclude soft-deleted threads
	query = query.Where("deleted_at IS NULL")

	var threads []model.Thread
	var nextToken string

	if getPinnedFirst && userID != nil {
		// Fetch all threads, prioritizing pinned ones
		if nextPageToken != nil && *nextPageToken != "" {
			var cursor struct {
				CreatedAt time.Time
				ID        int
			}
			if err := json.Unmarshal([]byte(*nextPageToken), &cursor); err != nil {
				r.logger.Errorf("Invalid nextPageToken: %v", err)
				return nil, "", fmt.Errorf("invalid pagination token")
			}
			query = query.Where("(created_at < ? OR (created_at = ? AND id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
		}

		// Apply sorting with pinned threads first
		query = query.Order("is_pinned DESC, created_at " + sortOrder + ", id " + sortOrder).Limit(limit)

		if err := query.
			Preload("Poll").
			Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
				return db.Order("poll_options.id ASC")
			}).
			Preload("Files").
			Preload("Categories").
			Preload("Hashtags").
			Preload("Mentions").
			Find(&threads).Error; err != nil {
			r.logger.Errorf("Failed to fetch threads: %v", err)
			return nil, "", err
		}
	} else {
		// Normal fetch without pinned priority
		if nextPageToken != nil && *nextPageToken != "" {
			var cursor struct {
				CreatedAt time.Time
				ID        int
			}
			if err := json.Unmarshal([]byte(*nextPageToken), &cursor); err != nil {
				r.logger.Errorf("Invalid nextPageToken: %v", err)
				return nil, "", fmt.Errorf("invalid pagination token")
			}
			query = query.Where("(created_at < ? OR (created_at = ? AND id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
		}

		// Apply sorting and limit
		if sortBy == "" {
			sortBy = "created_at"
		}
		if sortOrder == "" {
			sortOrder = "DESC"
		}
		query = query.Order(sortBy + " " + sortOrder + ", id " + sortOrder).Limit(limit)

		if err := query.
			Preload("Poll").
			Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
				return db.Order("poll_options.id ASC")
			}).
			Preload("Files").
			Preload("Categories").
			Preload("Hashtags").
			Preload("Mentions").
			Find(&threads).Error; err != nil {
			r.logger.Errorf("Failed to fetch threads: %v", err)
			return nil, "", err
		}
	}

	// Generate nextPageToken for the last thread
	if len(threads) > 0 {
		lastThread := threads[len(threads)-1]
		cursor := struct {
			CreatedAt time.Time
			ID        int
		}{lastThread.CreatedAt, int(lastThread.ID)}
		tokenBytes, err := json.Marshal(cursor)
		if err != nil {
			r.logger.Errorf("Failed to encode nextPageToken: %v", err)
			return threads, "", nil
		}
		nextToken = string(tokenBytes)
	}

	for _, thread := range threads {
		r.logger.Debugf("Thread ID=%d, BookmarkCount=%d", thread.ID, thread.BookmarkCount)
	}

	r.logger.Debugf("Threads fetched successfully: count=%d", len(threads))
	return threads, nextToken, nil
}

func (r *ThreadRepository) GetReplies(ctx context.Context, threadID int, offset, limit int) ([]model.Thread, int64, error) {
	r.logger.Debugf("Fetching replies for thread_id=%d...", threadID)

	query := r.db.WithContext(ctx).Model(&model.Thread{}).
		Where("reply_to_thread_id = ?", threadID).
		Where("deleted_at IS NULL")

	// Get total count for pagination
	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		r.logger.Errorf("Failed to count replies: %v", err)
		return nil, 0, err
	}

	// Apply pagination
	query = query.Offset(offset).Limit(limit).Order("created_at ASC")

	// Fetch replies with preloaded associations
	var replies []model.Thread
	if err := query.
		Preload("Poll").
		Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("poll_options.id ASC") // Order by id to ensure consistency
		}).
		Preload("Files").
		Preload("Categories").
		Preload("Hashtags").
		Preload("Mentions").
		Find(&replies).Error; err != nil {
		r.logger.Errorf("Failed to fetch replies: %v", err)
		return nil, 0, err
	}

	r.logger.Debugf("Replies fetched successfully: thread_id=%d, count=%d", threadID, len(replies))
	return replies, totalCount, nil
}

// GetFilesByThreadID retrieves all files associated with a thread.
func (r *ThreadRepository) GetFilesByThreadID(ctx context.Context, threadID int) ([]model.File, error) {
	r.logger.Debugf("Fetching files for thread_id=%d...", threadID)

	var files []model.File
	if err := r.db.WithContext(ctx).
		Where("thread_id = ?", threadID).
		Order("order_index ASC").
		Find(&files).Error; err != nil {
		r.logger.Errorf("Failed to fetch files: %v", err)
		return nil, err
	}

	r.logger.Debugf("Files fetched successfully: thread_id=%d, count=%d", threadID, len(files))
	return files, nil
}

func (r *ThreadRepository) GetBookmarkedThreads(ctx context.Context, userID int, nextPageToken *string, limit int, sortBy, sortOrder, searchQuery string) ([]model.Thread, string, error) {
	r.logger.Debugf("Fetching bookmarked threads for user_id=%d, search_query=%s...", userID, searchQuery)

	query := r.db.WithContext(ctx).Model(&model.Thread{}).
		Joins("INNER JOIN bookmarks ON bookmarks.thread_id = threads.id").
		Where("bookmarks.user_id = ?", userID).
		Where("threads.deleted_at IS NULL").
		Where("threads.scheduled_at IS NULL OR threads.scheduled_at <= ?", time.Now())

	// Apply search query
	if searchQuery != "" {
		query = query.Where("threads.content ILIKE ?", "%"+searchQuery+"%")
		r.logger.Debugf("Applied search query: %s", searchQuery)
	}

	// Handle cursor-based pagination
	var cursor struct {
		CreatedAt time.Time
		ID        int
	}
	if nextPageToken != nil && *nextPageToken != "" {
		if err := json.Unmarshal([]byte(*nextPageToken), &cursor); err != nil {
			r.logger.Errorf("Invalid nextPageToken: %v", err)
			return nil, "", fmt.Errorf("invalid pagination token")
		}
		query = query.Where("(threads.created_at < ? OR (threads.created_at = ? AND threads.id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}

	// Apply sorting and limit
	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "DESC"
	}
	query = query.Order("threads." + sortBy + " " + sortOrder + ", threads.id " + sortOrder).Limit(limit)

	// Fetch bookmarked threads with preloaded associations
	var threads []model.Thread
	if err := query.
		Preload("Poll").
		Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("poll_options.id ASC")
		}).
		Preload("Files").
		Preload("Categories").
		Preload("Hashtags").
		Preload("Mentions").
		Find(&threads).Error; err != nil {
		r.logger.Errorf("Failed to fetch bookmarked threads: %v", err)
		return nil, "", err
	}

	// Generate nextPageToken for the last thread
	var nextToken string
	if len(threads) > 0 {
		lastThread := threads[len(threads)-1]
		cursor = struct {
			CreatedAt time.Time
			ID        int
		}{lastThread.CreatedAt, int(lastThread.ID)}
		tokenBytes, err := json.Marshal(cursor)
		if err != nil {
			r.logger.Errorf("Failed to encode nextPageToken: %v", err)
			return threads, "", nil
		}
		nextToken = string(tokenBytes)
	}

	r.logger.Debugf("Bookmarked threads fetched successfully: user_id=%d, count=%d, search_query=%s", userID, len(threads), searchQuery)
	return threads, nextToken, nil
}

// UpdateThread updates an existing thread in the database.
func (r *ThreadRepository) UpdateThread(ctx context.Context, thread *model.Thread) error {
	r.logger.Debugf("Updating thread: id=%d...", thread.ID)

	if err := r.db.WithContext(ctx).Save(thread).Error; err != nil {
		r.logger.Errorf("Failed to update thread: %v", err)
		return err
	}

	r.logger.Debugf("Thread updated successfully: id=%d", thread.ID)
	return nil
}

// DeleteThread soft-deletes a thread by its ID.
func (r *ThreadRepository) DeleteThread(ctx context.Context, threadID int) error {
	r.logger.Debugf("Deleting thread: id=%d...", threadID)

	if err := r.db.WithContext(ctx).Delete(&model.Thread{}, threadID).Error; err != nil {
		r.logger.Errorf("Failed to delete thread: %v", err)
		return err
	}

	r.logger.Debugf("Thread deleted successfully: id=%d", threadID)
	return nil
}

// CreateLike creates a new like for a thread.
func (r *ThreadRepository) CreateLike(ctx context.Context, like *model.Like) error {
	r.logger.Debugf("Creating like for user_id=%d, thread_id=%d", like.UserID, like.ThreadID)
	if err := r.db.WithContext(ctx).Create(like).Error; err != nil {
		r.logger.Errorf("Failed to create like: %v", err)
		return err
	}
	return nil
}

// CheckLikeExists checks if a user has liked a thread.
func (r *ThreadRepository) CheckLikeExists(ctx context.Context, userID, threadID int) (bool, error) {
	r.logger.Debugf("Checking if like exists for user_id=%d, thread_id=%d", userID, threadID)
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Like{}).
		Where("user_id = ? AND thread_id = ?", userID, threadID).
		Count(&count).Error; err != nil {
		r.logger.Errorf("Failed to check like existence: %v", err)
		return false, err
	}
	return count > 0, nil
}

// DeleteLike removes a like from a thread.
func (r *ThreadRepository) DeleteLike(ctx context.Context, userID, threadID int) error {
	r.logger.Debugf("Deleting like for user_id=%d, thread_id=%d", userID, threadID)
	if err := r.db.WithContext(ctx).Unscoped().Where("user_id = ? AND thread_id = ?", userID, threadID).
		Delete(&model.Like{}).Error; err != nil {
		r.logger.Errorf("Failed to delete like: %v", err)
		return err
	}
	return nil
}

// CreateBookmark creates a new bookmark for a thread.
func (r *ThreadRepository) CreateBookmark(ctx context.Context, bookmark *model.Bookmark) error {
	r.logger.Debugf("Creating bookmark for user_id=%d, thread_id=%d", bookmark.UserID, bookmark.ThreadID)
	if err := r.db.WithContext(ctx).Create(bookmark).Error; err != nil {
		r.logger.Errorf("Failed to create bookmark: %v", err)
		return err
	}
	return nil
}

// CheckBookmarkExists checks if a user has bookmarked a thread.
func (r *ThreadRepository) CheckBookmarkExists(ctx context.Context, userID, threadID int) (bool, error) {
	r.logger.Debugf("Checking if bookmark exists for user_id=%d, thread_id=%d", userID, threadID)
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Bookmark{}).
		Where("user_id = ? AND thread_id = ?", userID, threadID).
		Count(&count).Error; err != nil {
		r.logger.Errorf("Failed to check bookmark existence: %v", err)
		return false, err
	}
	return count > 0, nil
}

// DeleteBookmark removes a bookmark from a thread.
func (r *ThreadRepository) DeleteBookmark(ctx context.Context, userID, threadID int) error {
	r.logger.Debugf("Deleting bookmark for user_id=%d, thread_id=%d", userID, threadID)
	if err := r.db.WithContext(ctx).Unscoped().Where("user_id = ? AND thread_id = ?", userID, threadID).
		Delete(&model.Bookmark{}).Error; err != nil {
		r.logger.Errorf("Failed to delete bookmark: %v", err)
		return err
	}
	return nil
}

// CreateCategory creates a new category.
func (r *ThreadRepository) CreateCategory(ctx context.Context, category *model.Category) error {
	r.logger.Debugf("Creating category: name=%s...", category.Name)

	if err := r.db.WithContext(ctx).Create(category).Error; err != nil {
		r.logger.Errorf("Failed to create category: %v", err)
		return err
	}

	r.logger.Debugf("Category created successfully: id=%d", category.ID)
	return nil
}

// GetCategoryByID retrieves a category by its ID.
func (r *ThreadRepository) GetCategoryByID(ctx context.Context, categoryID int) (*model.Category, error) {
	r.logger.Debugf("Fetching category by ID: %d...", categoryID)

	var category model.Category
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").First(&category, categoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Debugf("Category not found: id=%d", categoryID)
			return nil, err
		}
		r.logger.Errorf("Failed to fetch category: %v", err)
		return nil, err
	}

	r.logger.Debugf("Category fetched successfully: id=%d", category.ID)
	return &category, nil
}

// UpdateCategory updates an existing category.
func (r *ThreadRepository) UpdateCategory(ctx context.Context, category *model.Category) error {
	r.logger.Debugf("Updating category: id=%d...", category.ID)

	if err := r.db.WithContext(ctx).Save(category).Error; err != nil {
		r.logger.Errorf("Failed to update category: %v", err)
		return err
	}

	r.logger.Debugf("Category updated successfully: id=%d", category.ID)
	return nil
}

// DeleteCategory soft-`delete`s a category by its ID.
func (r *ThreadRepository) DeleteCategory(ctx context.Context, categoryID int) error {
	result := r.db.Model(&model.Category{}).Where("id = ?", categoryID).Update("deleted_at", gorm.Expr("NOW()"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// GetCategories retrieves all non-deleted categories.
func (r *ThreadRepository) GetCategories(ctx context.Context) ([]model.Category, error) {
	r.logger.Debug("Fetching all categories...")

	var categories []model.Category
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Find(&categories).Error; err != nil {
		r.logger.Errorf("Failed to fetch categories: %v", err)
		return nil, err
	}

	r.logger.Debugf("Categories fetched successfully: count=%d", len(categories))
	return categories, nil
}

// DeleteFilesByThreadID deletes all files associated with a specific thread.
func (r *ThreadRepository) DeleteFilesByThreadID(ctx context.Context, threadID int) error {
	r.logger.Debugf("Deleting files for thread_id=%d...", threadID)

	if err := r.db.WithContext(ctx).
		Where("thread_id = ?", threadID).
		Delete(&model.File{}).Error; err != nil {
		r.logger.Errorf("Failed to delete files for thread %d: %v", threadID, err)
		return err
	}

	r.logger.Debugf("Files deleted successfully for thread_id=%d", threadID)
	return nil
}

func (r *ThreadRepository) GetPollOptionVoteCount(ctx context.Context, pollOptionID int) (int, error) {
	r.logger.Debugf("Fetching vote count for poll option: id=%d...", pollOptionID)

	var count int64
	if err := r.db.WithContext(ctx).Model(&model.PollVote{}).
		Where("poll_option_id = ?", pollOptionID).
		Count(&count).Error; err != nil {
		r.logger.Errorf("Failed to fetch vote count: %v", err)
		return 0, err
	}

	r.logger.Debugf("Vote count fetched successfully: poll_option_id=%d, count=%d", pollOptionID, count)
	return int(count), nil
}

func (r *ThreadRepository) GetUserPollVote(ctx context.Context, userID int, pollID int) (int, error) {
	r.logger.Debugf("Fetching user vote for poll: user_id=%d, poll_id=%d...", userID, pollID)

	var vote struct {
		PollOptionID int `gorm:"column:poll_option_id"`
	}
	err := r.db.WithContext(ctx).Model(&model.PollVote{}).
		Select("poll_option_id").
		Where("user_id = ? AND poll_id = ?", userID, pollID).
		First(&vote).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil // No vote found
		}
		r.logger.Errorf("Failed to fetch user vote: %v", err)
		return 0, err
	}

	r.logger.Debugf("User vote fetched successfully: poll_option_id=%d", vote.PollOptionID)
	return vote.PollOptionID, nil
}

func (r *ThreadRepository) GetPollOptionsByPollID(ctx context.Context, pollID int) ([]model.PollOption, error) {
	var pollOptions []model.PollOption
	err := r.db.Where("poll_id = ?", pollID).Find(&pollOptions).Error
	if err != nil {
		return nil, err
	}
	return pollOptions, nil
}

// CheckReplyExists checks if a user has replied to a thread.
func (r *ThreadRepository) CheckReplyExists(ctx context.Context, userID, threadID int) (bool, error) {
	r.logger.Debugf("Checking if reply exists for user_id=%d, thread_id=%d", userID, threadID)
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Thread{}).
		Where("user_id = ? AND reply_to_thread_id = ? AND deleted_at IS NULL", userID, threadID).
		Count(&count).Error; err != nil {
		r.logger.Errorf("Failed to check reply existence: %v", err)
		return false, err
	}
	return count > 0, nil
}

// CheckRepostExists checks if a user has reposted a thread.
func (r *ThreadRepository) CheckRepostExists(ctx context.Context, userID, threadID int) (bool, error) {
	r.logger.Debugf("Checking if repost exists for user_id=%d, thread_id=%d", userID, threadID)
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Thread{}).
		Where("user_id = ? AND repost_of_thread_id = ? AND deleted_at IS NULL", userID, threadID).
		Count(&count).Error; err != nil {
		r.logger.Errorf("Failed to check repost existence: %v", err)
		return false, err
	}
	return count > 0, nil
}

func (r *ThreadRepository) UpdateRepostCount(ctx context.Context, threadID string, delta int) error {
	r.logger.Debugf("Updating repost count for thread_id=%s by delta=%d...", threadID, delta)

	result := r.db.WithContext(ctx).
		Model(&model.Thread{}).
		Where("id = ? AND deleted_at IS NULL", threadID).
		Update("repost_count", gorm.Expr("repost_count + ?", delta))
	if result.Error != nil {
		r.logger.Errorf("Failed to update repost count: %v", result.Error)
		return result.Error
	}
	if result.RowsAffected == 0 {
		r.logger.Debugf("Thread not found: id=%s", threadID)
		return result.Error
	}

	r.logger.Debugf("Repost count updated successfully: thread_id=%s", threadID)
	return nil
}

func (r *ThreadRepository) GetRepostThreadByOriginalThreadID(ctx context.Context, originalThreadID, userID string) (*model.Thread, error) {
	r.logger.Debugf("Fetching repost thread for original_thread_id=%s, user_id=%s...", originalThreadID, userID)

	var thread model.Thread
	if err := r.db.WithContext(ctx).
		Preload("Poll").
		Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("poll_options.id ASC")
		}).
		Preload("Files").
		Preload("Categories").
		Preload("Hashtags").
		Preload("Mentions").
		Where("repost_of_thread_id = ? AND user_id = ? AND deleted_at IS NULL", originalThreadID, userID).
		First(&thread).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			r.logger.Debugf("Repost thread not found: original_thread_id=%s, user_id=%s", originalThreadID, userID)
			return nil, err
		}
		r.logger.Errorf("Failed to fetch repost thread: %v", err)
		return nil, err
	}

	r.logger.Debugf("Repost thread fetched successfully: id=%d", thread.ID)
	return &thread, nil
}

// UpdateReplyCount updates the reply_count of a thread by a specified delta.
func (r *ThreadRepository) UpdateReplyCount(ctx context.Context, threadID int, delta int) error {
	r.logger.Debugf("Updating reply count for thread_id=%d by delta=%d...", threadID, delta)

	result := r.db.WithContext(ctx).
		Model(&model.Thread{}).
		Where("id = ?", threadID).
		Update("reply_count", gorm.Expr("GREATEST(reply_count + ?, 0)", delta))
	if result.Error != nil {
		r.logger.Errorf("Failed to update reply count: %v", result.Error)
		return result.Error
	}
	if result.RowsAffected == 0 {
		r.logger.Debugf("Thread not found or already deleted: id=%d", threadID)
		return gorm.ErrRecordNotFound
	}

	r.logger.Debugf("Reply count updated successfully: thread_id=%d", threadID)
	return nil
}

// GetHashtagsByThreadID retrieves all hashtags associated with a thread.
func (r *ThreadRepository) GetHashtagsByThreadID(ctx context.Context, threadID int) ([]model.Hashtag, error) {
	r.logger.Debugf("Fetching hashtags for thread_id=%d...", threadID)

	var hashtags []model.Hashtag
	if err := r.db.WithContext(ctx).
		Table("thread_hashtags").
		Joins("JOIN hashtags ON hashtags.id = thread_hashtags.hashtag_id").
		Where("thread_hashtags.thread_id = ?", threadID).
		Select("hashtags.*").
		Find(&hashtags).Error; err != nil {
		r.logger.Errorf("Failed to fetch hashtags for thread %d: %v", threadID, err)
		return nil, err
	}

	r.logger.Debugf("Hashtags fetched successfully: thread_id=%d, count=%d", threadID, len(hashtags))
	return hashtags, nil
}

// GetMentionsByThreadID retrieves all mentions associated with a thread.
func (r *ThreadRepository) GetMentionsByThreadID(ctx context.Context, threadID int) ([]model.Mention, error) {
	r.logger.Debugf("Fetching mentions for thread_id=%d...", threadID)

	var mentions []model.Mention
	if err := r.db.WithContext(ctx).
		Where("thread_id = ?", threadID).
		Find(&mentions).Error; err != nil {
		r.logger.Errorf("Failed to fetch mentions for thread %d: %v", threadID, err)
		return nil, err
	}

	r.logger.Debugf("Mentions fetched successfully: thread_id=%d, count=%d", threadID, len(mentions))
	return mentions, nil
}

// GetTrendingHashtags retrieves the top N trending hashtags based on thread usage, with an optional time filter.
func (r *ThreadRepository) GetTrendingHashtags(ctx context.Context, limit int) ([]struct {
	Hashtag     string
	ThreadCount int
}, error) {
	r.logger.Debugf("Fetching trending hashtags with limit=%d...", limit)

	query := r.db.WithContext(ctx).
		Table("thread_hashtags").
		Joins("JOIN hashtags ON hashtags.id = thread_hashtags.hashtag_id").
		Joins("JOIN threads ON threads.id = thread_hashtags.thread_id").
		Where("threads.deleted_at IS NULL")

	// Group by hashtag and count threads
	var hashtagTrends []struct {
		Hashtag     string
		ThreadCount int
	}
	if err := query.
		Select("hashtags.tag AS hashtag, COUNT(DISTINCT thread_hashtags.thread_id) AS thread_count").
		Group("hashtags.tag").
		Order("thread_count DESC").
		Limit(limit).
		Scan(&hashtagTrends).Error; err != nil {
		r.logger.Errorf("Failed to fetch trending hashtags: %v", err)
		return nil, err
	}

	r.logger.Debugf("Trending hashtags fetched successfully: count=%d", len(hashtagTrends))
	return hashtagTrends, nil
}

func (r *ThreadRepository) GetReplyThreads(ctx context.Context, userID int, nextPageToken *string, limit int, sortBy, sortOrder string, getPinnedFirst bool) ([]model.Thread, string, error) {
	r.logger.Debugf("Fetching reply threads for user_id=%d...", userID)

	query := r.db.WithContext(ctx).Model(&model.Thread{}).
		Where("user_id = ?", userID).
		Where("reply_to_thread_id IS NOT NULL").
		Where("deleted_at IS NULL").
		Where("scheduled_at IS NULL OR scheduled_at <= ?", time.Now())

	var threads []model.Thread
	var nextToken string

	if getPinnedFirst {
		// Fetch all reply threads, prioritizing pinned ones
		if nextPageToken != nil && *nextPageToken != "" {
			var cursor struct {
				CreatedAt time.Time
				ID        int
			}
			if err := json.Unmarshal([]byte(*nextPageToken), &cursor); err != nil {
				r.logger.Errorf("Invalid nextPageToken: %v", err)
				return nil, "", fmt.Errorf("invalid pagination token")
			}
			query = query.Where("(created_at < ? OR (created_at = ? AND id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
		}

		// Apply sorting with pinned threads first
		query = query.Order("is_pinned DESC, created_at " + sortOrder + ", id " + sortOrder).Limit(limit)

		if err := query.
			Preload("Poll").
			Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
				return db.Order("poll_options.id ASC")
			}).
			Preload("Files").
			Preload("Categories").
			Preload("Hashtags").
			Preload("Mentions").
			Find(&threads).Error; err != nil {
			r.logger.Errorf("Failed to fetch reply threads: %v", err)
			return nil, "", err
		}
	} else {
		// Normal fetch without pinned priority
		if nextPageToken != nil && *nextPageToken != "" {
			var cursor struct {
				CreatedAt time.Time
				ID        int
			}
			if err := json.Unmarshal([]byte(*nextPageToken), &cursor); err != nil {
				r.logger.Errorf("Invalid nextPageToken: %v", err)
				return nil, "", fmt.Errorf("invalid pagination token")
			}
			query = query.Where("(created_at < ? OR (created_at = ? AND id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
		}

		// Apply sorting and limit
		if sortBy == "" {
			sortBy = "created_at"
		}
		if sortOrder == "" {
			sortOrder = "DESC"
		}
		query = query.Order("created_at " + sortOrder + ", id " + sortOrder).Limit(limit)

		if err := query.
			Preload("Poll").
			Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
				return db.Order("poll_options.id ASC")
			}).
			Preload("Files").
			Preload("Categories").
			Preload("Hashtags").
			Preload("Mentions").
			Find(&threads).Error; err != nil {
			r.logger.Errorf("Failed to fetch reply threads: %v", err)
			return nil, "", err
		}
	}

	// Generate nextPageToken for the last thread
	if len(threads) > 0 {
		lastThread := threads[len(threads)-1]
		cursor := struct {
			CreatedAt time.Time
			ID        int
		}{lastThread.CreatedAt, int(lastThread.ID)}
		tokenBytes, err := json.Marshal(cursor)
		if err != nil {
			r.logger.Errorf("Failed to encode nextPageToken: %v", err)
			return threads, "", nil
		}
		nextToken = string(tokenBytes)
	}

	r.logger.Debugf("Reply threads fetched successfully: user_id=%d, count=%d", userID, len(threads))
	return threads, nextToken, nil
}

// GetLikedThreads retrieves all threads that the user has liked.
func (r *ThreadRepository) GetLikedThreads(ctx context.Context, userID int, nextPageToken *string, limit int, sortBy, sortOrder string) ([]model.Thread, string, error) {
	r.logger.Debugf("Fetching liked threads for user_id=%d...", userID)

	query := r.db.WithContext(ctx).Model(&model.Thread{}).
		Joins("INNER JOIN likes ON likes.thread_id = threads.id").
		Where("likes.user_id = ?", userID).
		Where("threads.deleted_at IS NULL").
		Where("threads.scheduled_at IS NULL OR threads.scheduled_at <= ?", time.Now())

	// Handle cursor-based pagination
	var cursor struct {
		CreatedAt time.Time
		ID        int
	}
	if nextPageToken != nil && *nextPageToken != "" {
		if err := json.Unmarshal([]byte(*nextPageToken), &cursor); err != nil {
			r.logger.Errorf("Invalid nextPageToken: %v", err)
			return nil, "", fmt.Errorf("invalid pagination token")
		}
		query = query.Where("(threads.created_at < ? OR (threads.created_at = ? AND threads.id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}

	// Apply sorting and limit
	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "DESC"
	}
	query = query.Order("threads." + sortBy + " " + sortOrder + ", threads.id " + sortOrder).Limit(limit)

	// Fetch threads with preloaded associations
	var threads []model.Thread
	if err := query.
		Preload("Poll").
		Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("poll_options.id ASC")
		}).
		Preload("Files").
		Preload("Categories").
		Preload("Hashtags").
		Preload("Mentions").
		Find(&threads).Error; err != nil {
		r.logger.Errorf("Failed to fetch liked threads: %v", err)
		return nil, "", err
	}

	// Generate nextPageToken for the last thread
	var nextToken string
	if len(threads) > 0 {
		lastThread := threads[len(threads)-1]
		cursor = struct {
			CreatedAt time.Time
			ID        int
		}{lastThread.CreatedAt, int(lastThread.ID)}
		tokenBytes, err := json.Marshal(cursor)
		if err != nil {
			r.logger.Errorf("Failed to encode nextPageToken: %v", err)
			return threads, "", nil
		}
		nextToken = string(tokenBytes)
	}

	r.logger.Debugf("Liked threads fetched successfully: user_id=%d, count=%d", userID, len(threads))
	return threads, nextToken, nil
}

func (r *ThreadRepository) GetThreadsByHashtag(ctx context.Context, hashtag string, nextPageToken *string, limit int) ([]model.Thread, string, error) {
	r.logger.Debugf("Fetching threads for hashtag: %s...", hashtag)

	query := r.db.WithContext(ctx).Model(&model.Thread{}).
		Joins("INNER JOIN thread_hashtags ON thread_hashtags.thread_id = threads.id").
		Joins("INNER JOIN hashtags ON hashtags.id = thread_hashtags.hashtag_id").
		Where("hashtags.tag = ?", hashtag).
		Where("threads.deleted_at IS NULL").
		Where("threads.scheduled_at IS NULL OR threads.scheduled_at <= ?", time.Now())

	// Handle cursor-based pagination
	var cursor struct {
		LikeCount int
		CreatedAt time.Time
		ID        int
	}
	if nextPageToken != nil && *nextPageToken != "" {
		if err := json.Unmarshal([]byte(*nextPageToken), &cursor); err != nil {
			r.logger.Errorf("Invalid nextPageToken: %v", err)
			return nil, "", fmt.Errorf("invalid pagination token")
		}
		query = query.Where("(threads.like_count < ? OR (threads.like_count = ? AND threads.created_at < ?) OR (threads.like_count = ? AND threads.created_at = ? AND threads.id < ?))",
			cursor.LikeCount, cursor.LikeCount, cursor.CreatedAt, cursor.LikeCount, cursor.CreatedAt, cursor.ID)
	}

	// Apply sorting by like count (descending) and then by creation date
	query = query.Order("threads.like_count DESC, threads.created_at DESC, threads.id DESC").Limit(limit)

	// Fetch threads with preloaded associations
	var threads []model.Thread
	if err := query.
		Preload("Poll").
		Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("poll_options.id ASC")
		}).
		Preload("Files").
		Preload("Categories").
		Preload("Hashtags").
		Preload("Mentions").
		Find(&threads).Error; err != nil {
		r.logger.Errorf("Failed to fetch threads by hashtag: %v", err)
		return nil, "", err
	}

	// Generate nextPageToken for the last thread
	var nextToken string
	if len(threads) > 0 {
		lastThread := threads[len(threads)-1]
		cursor = struct {
			LikeCount int
			CreatedAt time.Time
			ID        int
		}{lastThread.LikeCount, lastThread.CreatedAt, int(lastThread.ID)}
		tokenBytes, err := json.Marshal(cursor)
		if err != nil {
			r.logger.Errorf("Failed to encode nextPageToken: %v", err)
			return threads, "", nil
		}
		nextToken = string(tokenBytes)
	}

	r.logger.Debugf("Threads fetched successfully for hashtag: %s, count=%d", hashtag, len(threads))
	return threads, nextToken, nil
}

// ExploreThreads performs a fuzzy search for threads, tolerating typos, for the Explore Page.
// Returns a maximum of 20 threads ranked by relevance based on the selected tab.
func (r *ThreadRepository) ExploreThreads(ctx context.Context, userID string, query string, exploreTab ExploreTab) ([]*model.Thread, error) {
	r.logger.Debugf("Fetching threads with fuzzy search: user_id=%s, query=%s, exploreTab=%v...", userID, query, exploreTab)

	// Convert userID string to int for database query
	userIDInt, err := strconv.Atoi(userID)
	if err != nil {
		r.logger.Errorf("Invalid user ID format: %v", err)
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	var allThreads []model.Thread

	// 1. Fetch a broad, relevant set of candidate threads, dynamically calculating engagement metrics.
	if err := r.db.WithContext(ctx).
		Model(&model.Thread{}).
		Select("threads.*, (like_count + repost_count) as engagement_score").
		Where("deleted_at IS NULL").
		Where("scheduled_at IS NULL OR scheduled_at <= ?", time.Now()).
		Where("user_id = ?", userIDInt).
		Limit(1000).
		Find(&allThreads).Error; err != nil {
		r.logger.Errorf("Failed to fetch initial thread set: %v", err)
		return nil, fmt.Errorf("failed to fetch initial thread set: %w", err)
	}

	const maxThreads = 20
	if query == "" {
		// No fuzzy search, apply tab-based sorting and limit to maxThreads
		var threads []model.Thread
		query := r.db.WithContext(ctx).Model(&model.Thread{}).
			Where("deleted_at IS NULL").
			Where("scheduled_at IS NULL OR scheduled_at <= ?", time.Now()).
			Where("user_id = ?", userIDInt)

		if exploreTab == TOP {
			query = query.Order("engagement_score DESC, created_at DESC, id DESC")
		} else if exploreTab == LATEST {
			query = query.Order("created_at DESC, id DESC")
		}

		query = query.Limit(maxThreads)
		if err := query.
			Preload("Poll").
			Preload("Poll.Options", func(db *gorm.DB) *gorm.DB {
				return db.Order("poll_options.id ASC")
			}).
			Preload("Files").
			Preload("Categories").
			Preload("Hashtags").
			Preload("Mentions").
			Find(&threads).Error; err != nil {
			r.logger.Errorf("Failed to fetch threads: %v", err)
			return nil, err
		}

		result := make([]*model.Thread, len(threads))
		for i, thread := range threads {
			result[i] = &thread
		}
		return result, nil
	}

	// 2. Apply fuzzy search with Damerau-Levenshtein
	query = strings.ToLower(query)

	type ThreadRelevance struct {
		Thread          *model.Thread
		Distance        int
		IsSubstring     bool
		EngagementScore int
	}
	var rankedThreads []ThreadRelevance

	// Calculate distance and filter out irrelevant results
	var maxAllowedDistance int
	queryLen := len(query)
	if queryLen <= 4 {
		maxAllowedDistance = 1
	} else if queryLen <= 8 {
		maxAllowedDistance = 2
	} else {
		maxAllowedDistance = 3
	}

	for i := range allThreads {
		content := strings.ToLower(allThreads[i].Content)
		contentDist := damerauLevenshtein(query, content)
		isSubstring := strings.Contains(content, query)

		if isSubstring || contentDist <= maxAllowedDistance {
			rankedThreads = append(rankedThreads, ThreadRelevance{
				Thread:          &allThreads[i],
				Distance:        contentDist,
				IsSubstring:     isSubstring,
				EngagementScore: allThreads[i].LikeCount + allThreads[i].RepostCount,
			})
		}
	}

	// 3. Sort the filtered, relevant threads
	sort.Slice(rankedThreads, func(i, j int) bool {
		if rankedThreads[i].IsSubstring != rankedThreads[j].IsSubstring {
			return rankedThreads[i].IsSubstring
		}
		if rankedThreads[i].Distance != rankedThreads[j].Distance {
			return rankedThreads[i].Distance < rankedThreads[j].Distance
		}
		if exploreTab == TOP {
			return rankedThreads[i].EngagementScore > rankedThreads[j].EngagementScore
		}
		return rankedThreads[i].Thread.CreatedAt.After(rankedThreads[j].Thread.CreatedAt)
	})

	// 4. Build the final result slice, respecting the maxThreads limit
	var results []*model.Thread
	resultCount := min(maxThreads, len(rankedThreads))
	for i := 0; i < resultCount; i++ {
		results = append(results, rankedThreads[i].Thread)
	}

	r.logger.Debugf("Threads fetched successfully with fuzzy search: count=%d", len(results))
	return results, nil
}

// [Existing GetThreads and remaining methods remain unchanged]

// damerauLevenshtein calculates the Damerau-Levenshtein distance between two strings.
func damerauLevenshtein(s1, s2 string) int {
	m, n := len(s1), len(s2)
	if m == 0 {
		return n
	}
	if n == 0 {
		return m
	}
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := 0; i <= m; i++ {
		dp[i][0] = i
	}
	for j := 0; j <= n; j++ {
		dp[0][j] = j
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			cost := 1
			if s1[i-1] == s2[j-1] {
				cost = 0
			}
			dp[i][j] = min(
				dp[i-1][j]+1,
				dp[i][j-1]+1,
				dp[i-1][j-1]+cost,
			)
			if i > 1 && j > 1 && s1[i-1] == s2[j-2] && s1[i-2] == s2[j-1] {
				dp[i][j] = min(dp[i][j], dp[i-2][j-2]+cost)
			}
		}
	}
	return dp[m][n]
}

// min returns the minimum of a variable number of integers.
func min(vars ...int) int {
	if len(vars) == 0 {
		return 0
	}
	minVal := vars[0]
	for _, v := range vars {
		if v < minVal {
			minVal = v
		}
	}
	return minVal
}

// ExploreTab is an enum to match the proto definition (defined here for repository context).
type ExploreTab int32

const (
	TOP    ExploreTab = 0
	LATEST ExploreTab = 1
)
