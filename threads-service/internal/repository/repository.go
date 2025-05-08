package repository

import (
	"context"
	"encoding/json"
	"fmt"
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

// GetThreadByID retrieves a thread by its ID, preloading associated data.
func (r *ThreadRepository) GetThreadByID(ctx context.Context, threadID int) (*model.Thread, error) {
	r.logger.Debugf("Fetching thread by ID: %d...", threadID)

	var thread model.Thread
	if err := r.db.WithContext(ctx).
		Preload("Poll").
		Preload("Files").
		First(&thread, threadID).Error; err != nil {
		r.logger.Errorf("Failed to fetch thread: %v", err)
		return nil, err
	}

	r.logger.Debugf("Thread fetched successfully: id=%d", thread.ID)
	return &thread, nil
}

// GetThreads retrieves a list of threads with cursor-based pagination, filtering, and sorting.
func (r *ThreadRepository) GetThreads(ctx context.Context, userID *int, searchQuery *string, nextPageToken *string, limit int, sortBy, sortOrder string) ([]model.Thread, string, error) {
	r.logger.Debug("Fetching threads...")

	query := r.db.WithContext(ctx).Model(&model.Thread{})

	// Apply userID filter (e.g., for Following tab)
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	// Apply search query (simplified for now)
	if searchQuery != nil && *searchQuery != "" {
		searchTerm := "%" + strings.ToLower(*searchQuery) + "%"
		query = query.Where("LOWER(content) LIKE ?", searchTerm)
	}

	// Exclude scheduled threads that aren't ready yet
	query = query.Where("scheduled_at IS NULL OR scheduled_at <= ?", time.Now())

	// Exclude soft-deleted threads
	query = query.Where("deleted_at IS NULL")

	// Handle cursor-based pagination
	var cursor struct {
		CreatedAt time.Time
		ID        int
	}
	if nextPageToken != nil && *nextPageToken != "" {
		// Decode the nextPageToken (assumed to be a JSON string of {created_at, id})
		if err := json.Unmarshal([]byte(*nextPageToken), &cursor); err != nil {
			r.logger.Errorf("Invalid nextPageToken: %v", err)
			return nil, "", fmt.Errorf("invalid pagination token")
		}
		// Fetch threads before the cursor
		query = query.Where("(created_at < ? OR (created_at = ? AND id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}

	// Get total count for pagination (optional, can be omitted for performance)
	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		r.logger.Errorf("Failed to count threads: %v", err)
		return nil, "", err
	}

	// Apply sorting and limit
	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "DESC"
	}
	// Always sort by created_at first, then id to ensure consistent ordering
	query = query.Order("created_at " + sortOrder + ", id " + sortOrder).Limit(limit)

	// Fetch threads
	var threads []model.Thread
	if err := query.Preload("Poll").Preload("Files").Find(&threads).Error; err != nil {
		r.logger.Errorf("Failed to fetch threads: %v", err)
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
			return threads, "", nil // Return threads even if token generation fails
		}
		nextToken = string(tokenBytes)
	}

	r.logger.Debugf("Threads fetched successfully: count=%d, total=%d", len(threads), totalCount)
	return threads, nextToken, nil
}

// GetReplies retrieves replies for a thread with pagination.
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

	// Fetch replies
	var replies []model.Thread
	if err := query.Preload("Poll").Preload("Files").Find(&replies).Error; err != nil {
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

func (r *ThreadRepository) CreateLike(ctx context.Context, like *model.Like) error {
	r.logger.Debugf("Creating like for user_id=%d, thread_id=%d", like.UserID, like.ThreadID)
	if err := r.db.WithContext(ctx).Create(like).Error; err != nil {
		r.logger.Errorf("Failed to create like: %v", err)
		return err
	}
	return nil
}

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

func (r *ThreadRepository) DeleteLike(ctx context.Context, userID, threadID int) error {
	r.logger.Debugf("Deleting like for user_id=%d, thread_id=%d", userID, threadID)
	if err := r.db.WithContext(ctx).Where("user_id = ? AND thread_id = ?", userID, threadID).
		Delete(&model.Like{}).Error; err != nil {
		r.logger.Errorf("Failed to delete like: %v", err)
		return err
	}
	return nil
}

func (r *ThreadRepository) CreateBookmark(ctx context.Context, bookmark *model.Bookmark) error {
	r.logger.Debugf("Creating bookmark for user_id=%d, thread_id=%d", bookmark.UserID, bookmark.ThreadID)
	if err := r.db.WithContext(ctx).Create(bookmark).Error; err != nil {
		r.logger.Errorf("Failed to create bookmark: %v", err)
		return err
	}
	return nil
}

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

func (r *ThreadRepository) DeleteBookmark(ctx context.Context, userID, threadID int) error {
	r.logger.Debugf("Deleting bookmark for user_id=%d, thread_id=%d", userID, threadID)
	if err := r.db.WithContext(ctx).Where("user_id = ? AND thread_id = ?", userID, threadID).
		Delete(&model.Bookmark{}).Error; err != nil {
		r.logger.Errorf("Failed to delete bookmark: %v", err)
		return err
	}
	return nil
}
