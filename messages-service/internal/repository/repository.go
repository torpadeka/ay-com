package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/torpadeka/ay-com/messages-service/internal/logger"
	"github.com/torpadeka/ay-com/messages-service/internal/model"
)

type MessageRepository struct {
	db     *gorm.DB
	logger *logger.Logger
}

func NewMessageRepository(db *gorm.DB, logger *logger.Logger) *MessageRepository {
	return &MessageRepository{
		db:     db,
		logger: logger,
	}
}

func (r *MessageRepository) CreateChatRoom(ctx context.Context, creatorID int, name string, participantIDs []int, isDirectMessage bool) (uint, error) {
	chatRoom := model.ChatRoom{
		Name:            name,
		CreatorID:       creatorID,
		IsDirectMessage: isDirectMessage,
	}

	tx := r.db.WithContext(ctx).Begin()
	if err := tx.Create(&chatRoom).Error; err != nil {
		tx.Rollback()
		r.logger.Errorf("Failed to create chat room: %v", err)
		return 0, err
	}

	// Create a map to track unique user IDs
	uniqueParticipants := make(map[int]struct{})
	uniqueParticipants[creatorID] = struct{}{} // Add creator

	// Add participant IDs, skipping duplicates
	for _, userID := range participantIDs {
		if _, exists := uniqueParticipants[userID]; !exists {
			uniqueParticipants[userID] = struct{}{}
		}
	}

	// Build participants slice with unique entries
	participants := make([]model.ChatRoomParticipant, 0, len(uniqueParticipants))
	for userID := range uniqueParticipants {
		participants = append(participants, model.ChatRoomParticipant{
			ChatRoomID: chatRoom.ID,
			UserID:     userID,
			JoinedAt:   time.Now(),
		})
	}

	if len(participants) == 0 {
		tx.Rollback()
		r.logger.Error("No valid participants to add")
		return 0, fmt.Errorf("no valid participants to add")
	}

	if err := tx.Create(&participants).Error; err != nil {
		tx.Rollback()
		r.logger.Errorf("Failed to add participants: %v", err)
		return 0, err
	}

	if err := tx.Commit().Error; err != nil {
		r.logger.Errorf("Failed to commit transaction: %v", err)
		return 0, err
	}

	return chatRoom.ID, nil
}

func (r *MessageRepository) SaveMessage(ctx context.Context, userID int, chatRoomID uint, content string, mediaURLs []string) (uint, time.Time, error) {
	message := model.Message{
		ChatRoomID: chatRoomID,
		UserID:     userID,
		Content:    content,
		MediaURLs:  mediaURLs,
	}

	if err := r.db.WithContext(ctx).Create(&message).Error; err != nil {
		r.logger.Errorf("Failed to save message: %v", err)
		return 0, time.Time{}, err
	}

	return message.ID, message.CreatedAt, nil
}

func (r *MessageRepository) GetMessages(ctx context.Context, chatRoomID uint, userID int) ([]model.Message, error) {
	query := r.db.WithContext(ctx).Model(&model.Message{}).
		Where("chat_room_id = ?", chatRoomID).
		Where("deleted_at IS NULL").
		Where("is_unsent = false").
		Order("created_at ASC")

	var messages []model.Message
	if err := query.Find(&messages).Error; err != nil {
		r.logger.Errorf("Failed to fetch messages: %v", err)
		return nil, err
	}

	return messages, nil
}

func (r *MessageRepository) AddParticipant(ctx context.Context, chatRoomID uint, userID int) error {
	participant := model.ChatRoomParticipant{
		ChatRoomID: chatRoomID,
		UserID:     userID,
		JoinedAt:   time.Now(),
	}

	if err := r.db.WithContext(ctx).Create(&participant).Error; err != nil {
		r.logger.Errorf("Failed to add participant: %v", err)
		return err
	}

	return nil
}

func (r *MessageRepository) RemoveParticipant(ctx context.Context, chatRoomID uint, userID int) error {
	if err := r.db.WithContext(ctx).Where("chat_room_id = ? AND user_id = ?", chatRoomID, userID).Delete(&model.ChatRoomParticipant{}).Error; err != nil {
		r.logger.Errorf("Failed to remove participant: %v", err)
		return err
	}

	return nil
}

func (r *MessageRepository) DeleteConversation(ctx context.Context, chatRoomID uint, userID int) error {
	if err := r.db.WithContext(ctx).Where("chat_room_id = ? AND user_id = ?", chatRoomID, userID).Delete(&model.Message{}).Error; err != nil {
		r.logger.Errorf("Failed to delete conversation: %v", err)
		return err
	}
	return nil
}

func (r *MessageRepository) UnsendMessage(ctx context.Context, messageID uint, userID int) error {
	// The existing UnsendMessage already fetches the message and checks the 1-minute limit
	var message model.Message
	if err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", messageID, userID).First(&message).Error; err != nil {
		r.logger.Errorf("Message not found or unauthorized: %v", err)
		return err
	}

	if time.Since(message.CreatedAt) > time.Minute {
		r.logger.Errorf("Unsend attempt outside 1-minute window")
		return fmt.Errorf("cannot unsend message after 1 minute")
	}

	if err := r.db.WithContext(ctx).Model(&message).Update("is_unsent", true).Error; err != nil {
		r.logger.Errorf("Failed to unsend message: %v", err)
		return err
	}

	return nil
}

func (r *MessageRepository) SearchMessages(ctx context.Context, chatRoomID uint, userID int, searchQuery string) ([]model.Message, error) {
	query := r.db.WithContext(ctx).Model(&model.Message{}).
		Where("chat_room_id = ?", chatRoomID).
		Where("user_id = ?", userID).
		Where("deleted_at IS NULL").
		Where("is_unsent = false").
		Where("content ILIKE ?", "%"+searchQuery+"%").
		Order("created_at DESC").Limit(10)

	var messages []model.Message
	if err := query.Find(&messages).Error; err != nil {
		r.logger.Errorf("Failed to search messages: %v", err)
		return nil, err
	}

	return messages, nil
}

func (r *MessageRepository) GetUserChatRooms(ctx context.Context, userID int) ([]struct {
	ChatRoomID      uint
	Name            string
	IsDirectMessage bool
	LastMessage     string
	LastMessageAt   time.Time
	UnreadCount     int32
}, error) {
	// Subquery to get the last message details (content and created_at) for each chat room
	subquery := r.db.WithContext(ctx).Raw(`
        SELECT chat_room_id, content, created_at as last_message_at
        FROM messages
        WHERE (chat_room_id, created_at) IN (
            SELECT chat_room_id, MAX(created_at)
            FROM messages
            WHERE chat_room_id IN (?) AND deleted_at IS NULL
            GROUP BY chat_room_id
        ) AND deleted_at IS NULL
    `, r.db.Model(&model.ChatRoomParticipant{}).
		Where("user_id = ?", userID).
		Select("chat_room_id"))

	query := r.db.WithContext(ctx).Model(&model.ChatRoom{}).
		Select("chat_rooms.id as chat_room_id, chat_rooms.name, chat_rooms.is_direct_message, msg.content as last_message, msg.last_message_at, COALESCE(SUM(CASE WHEN messages.is_read = false AND messages.user_id != ? THEN 1 ELSE 0 END), 0) as unread_count",
			userID).
		Joins("LEFT JOIN (?) msg ON msg.chat_room_id = chat_rooms.id",
			subquery).
		Joins("INNER JOIN chat_room_participants ON chat_room_participants.chat_room_id = chat_rooms.id").
		Joins("LEFT JOIN messages ON messages.chat_room_id = chat_rooms.id AND messages.deleted_at IS NULL").
		Where("chat_room_participants.user_id = ?", userID).
		Where("chat_rooms.deleted_at IS NULL").
		Group("chat_rooms.id, chat_rooms.name, chat_rooms.is_direct_message, msg.content, msg.last_message_at")

	var chatRooms []struct {
		ChatRoomID      uint
		Name            string
		IsDirectMessage bool
		LastMessage     string
		LastMessageAt   time.Time
		UnreadCount     int32
	}

	r.logger.Infof("Generated SQL: %s", query.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx
	}))

	if err := query.Find(&chatRooms).Error; err != nil {
		r.logger.Errorf("Failed to fetch user chat rooms: %v", err)
		return nil, err
	}

	return chatRooms, nil
}

func (r *MessageRepository) GetChatRoomParticipants(ctx context.Context, chatRoomID uint) ([]int, error) {
	var participants []struct {
		UserID int `gorm:"column:user_id"`
	}
	if err := r.db.WithContext(ctx).Model(&model.ChatRoomParticipant{}).
		Where("chat_room_id = ?", chatRoomID).
		Select("user_id").
		Find(&participants).Error; err != nil {
		r.logger.Errorf("Failed to fetch participants for chat room %d: %v", chatRoomID, err)
		return nil, err
	}

	// Convert to slice of ints
	result := make([]int, len(participants))
	for i, p := range participants {
		result[i] = p.UserID
	}

	r.logger.Infof("Fetched participants for chat room %d: count=%d", chatRoomID, len(result))
	return result, nil
}

// GetMessageByID retrieves a message by its ID
func (r *MessageRepository) GetMessageByID(ctx context.Context, id uint) (*model.Message, error) {
	var message model.Message
	if err := r.db.WithContext(ctx).Where("id = ?", id).Where("deleted_at IS NULL").First(&message).Error; err != nil {
		r.logger.Errorf("Failed to fetch message with ID %d: %v", id, err)
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("message not found")
		}
		return nil, err
	}
	return &message, nil
}
