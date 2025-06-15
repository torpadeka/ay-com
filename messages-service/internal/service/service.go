package service

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/torpadeka/ay-com/messages-service/internal/logger"
	"github.com/torpadeka/ay-com/messages-service/internal/repository"
	"github.com/torpadeka/ay-com/messages-service/internal/websocket"
	"github.com/torpadeka/ay-com/messages-service/proto"
)

type MessagesService struct {
	proto.UnimplementedMessagesServiceServer
	repo   *repository.MessageRepository
	hub    *websocket.Hub
	logger *logger.Logger
}

func NewMessagesService(repo *repository.MessageRepository, hub *websocket.Hub, logger *logger.Logger) *MessagesService {
	return &MessagesService{
		repo:   repo,
		hub:    hub,
		logger: logger,
	}
}

func (s *MessagesService) CreateChatRoom(ctx context.Context, req *proto.CreateChatRoomRequest) (*proto.CreateChatRoomResponse, error) {
	s.logger.Debug("Creating chat room...")

	if req.CreatorId == "" {
		s.logger.Error("Missing creator ID")
		return nil, status.Error(codes.InvalidArgument, "Creator ID is required")
	}

	creatorID, err := strconv.Atoi(req.CreatorId)
	if err != nil {
		s.logger.Errorf("Invalid creator ID: %s", req.CreatorId)
		return nil, status.Error(codes.InvalidArgument, "Invalid creator ID")
	}

	participantIDs := make([]int, len(req.ParticipantIds))
	for i, pid := range req.ParticipantIds {
		id, err := strconv.Atoi(pid)
		if err != nil {
			s.logger.Errorf("Invalid participant ID: %s", pid)
			return nil, status.Error(codes.InvalidArgument, "Invalid participant ID")
		}
		participantIDs[i] = id
	}

	chatRoomID, err := s.repo.CreateChatRoom(ctx, creatorID, req.Name, participantIDs, req.IsDirectMessage)
	if err != nil {
		s.logger.Errorf("Failed to create chat room: %v", err)
		return nil, status.Error(codes.Internal, "Failed to create chat room")
	}

	s.logger.Infof("Chat room created: id=%d, creator_id=%d", chatRoomID, creatorID)
	return &proto.CreateChatRoomResponse{
		ChatRoomId: fmt.Sprint(chatRoomID),
		Message:    "Chat room created successfully",
	}, nil
}

func (s *MessagesService) SendMessage(ctx context.Context, req *proto.SendMessageRequest) (*proto.SendMessageResponse, error) {
	s.logger.Debug("Sending message...")

	if req.UserId == "" || req.ChatRoomId == "" {
		s.logger.Error("Missing required fields")
		return nil, status.Error(codes.InvalidArgument, "User ID, chat room ID, and content are required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	chatRoomID, err := strconv.Atoi(req.ChatRoomId)
	if err != nil {
		s.logger.Errorf("Invalid chat room ID: %s", req.ChatRoomId)
		return nil, status.Error(codes.InvalidArgument, "Invalid chat room ID")
	}

	messageID, createdAt, err := s.repo.SaveMessage(ctx, userID, uint(chatRoomID), req.Content, req.MediaUrls)
	if err != nil {
		s.logger.Errorf("Failed to send message: %v", err)
		return nil, status.Error(codes.Internal, "Failed to send message")
	}

	if len(req.MediaUrls) == 0 && req.Content == "" {
		s.logger.Error("Message contains nothing")
		return nil, status.Error(codes.InvalidArgument, "Content or files are required")
	}

	// Broadcast the message to all connected WebSocket clients
	msg := &proto.Message{
		Id:         fmt.Sprint(messageID),
		UserId:     fmt.Sprint(userID),
		ChatRoomId: fmt.Sprint(chatRoomID),
		Content:    req.Content,
		MediaUrls:  req.MediaUrls,
		CreatedAt:  createdAt.Format(time.RFC3339),
	}
	s.hub.BroadcastMessage(msg)

	s.logger.Infof("Message sent: id=%d, chat_room_id=%d, user_id=%d", messageID, chatRoomID, userID)
	return &proto.SendMessageResponse{
		MessageId: fmt.Sprint(messageID),
		CreatedAt: createdAt.Format(time.RFC3339),
	}, nil
}

func (s *MessagesService) GetMessages(ctx context.Context, req *proto.GetMessagesRequest) (*proto.GetMessagesResponse, error) {
	s.logger.Debug("Fetching messages...")

	if req.ChatRoomId == "" || req.UserId == "" {
		s.logger.Error("Missing required fields")
		return nil, status.Error(codes.InvalidArgument, "Chat room ID and user ID are required")
	}

	chatRoomID, err := strconv.Atoi(req.ChatRoomId)
	if err != nil {
		s.logger.Errorf("Invalid chat room ID: %s", req.ChatRoomId)
		return nil, status.Error(codes.InvalidArgument, "Invalid chat room ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	messages, err := s.repo.GetMessages(ctx, uint(chatRoomID), userID)
	if err != nil {
		s.logger.Errorf("Failed to fetch messages: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch messages")
	}

	protoMessages := make([]*proto.Message, len(messages))
	for i, msg := range messages {
		protoMessages[i] = &proto.Message{
			Id:         fmt.Sprint(msg.ID),
			UserId:     fmt.Sprint(msg.UserID),
			ChatRoomId: fmt.Sprint(msg.ChatRoomID),
			Content:    msg.Content,
			MediaUrls:  msg.MediaURLs,
			CreatedAt:  msg.CreatedAt.Format(time.RFC3339),
			IsRead:     msg.IsRead,
			IsUnsent:   msg.IsUnsent,
		}
	}

	s.logger.Infof("Messages fetched: chat_room_id=%d, count=%d", chatRoomID, len(messages))
	return &proto.GetMessagesResponse{
		Messages: protoMessages,
	}, nil
}

func (s *MessagesService) AddParticipant(ctx context.Context, req *proto.AddParticipantRequest) (*proto.AddParticipantResponse, error) {
	s.logger.Debug("Adding participant...")

	if req.ChatRoomId == "" || req.UserId == "" {
		s.logger.Error("Missing required fields")
		return nil, status.Error(codes.InvalidArgument, "Chat room ID and user ID are required")
	}

	chatRoomID, err := strconv.Atoi(req.ChatRoomId)
	if err != nil {
		s.logger.Errorf("Invalid chat room ID: %s", req.ChatRoomId)
		return nil, status.Error(codes.InvalidArgument, "Invalid chat room ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	if err := s.repo.AddParticipant(ctx, uint(chatRoomID), userID); err != nil {
		s.logger.Errorf("Failed to add participant: %v", err)
		return nil, status.Error(codes.Internal, "Failed to add participant")
	}

	s.logger.Infof("Participant added: chat_room_id=%d, user_id=%d", chatRoomID, userID)
	return &proto.AddParticipantResponse{
		Message: "Participant added successfully",
	}, nil
}

func (s *MessagesService) RemoveParticipant(ctx context.Context, req *proto.RemoveParticipantRequest) (*proto.RemoveParticipantResponse, error) {
	s.logger.Debug("Removing participant...")

	if req.ChatRoomId == "" || req.UserId == "" {
		s.logger.Error("Missing required fields")
		return nil, status.Error(codes.InvalidArgument, "Chat room ID and user ID are required")
	}

	chatRoomID, err := strconv.Atoi(req.ChatRoomId)
	if err != nil {
		s.logger.Errorf("Invalid chat room ID: %s", req.ChatRoomId)
		return nil, status.Error(codes.InvalidArgument, "Invalid chat room ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	if err := s.repo.RemoveParticipant(ctx, uint(chatRoomID), userID); err != nil {
		s.logger.Errorf("Failed to remove participant: %v", err)
		return nil, status.Error(codes.Internal, "Failed to remove participant")
	}

	s.logger.Infof("Participant removed: chat_room_id=%d, user_id=%d", chatRoomID, userID)
	return &proto.RemoveParticipantResponse{
		Message: "Participant removed successfully",
	}, nil
}

func (s *MessagesService) DeleteConversation(ctx context.Context, req *proto.DeleteConversationRequest) (*proto.DeleteConversationResponse, error) {
	s.logger.Debug("Deleting conversation...")

	if req.ChatRoomId == "" || req.UserId == "" {
		s.logger.Error("Missing required fields")
		return nil, status.Error(codes.InvalidArgument, "Chat room ID and user ID are required")
	}

	chatRoomID, err := strconv.Atoi(req.ChatRoomId)
	if err != nil {
		s.logger.Errorf("Invalid chat room ID: %s", req.ChatRoomId)
		return nil, status.Error(codes.InvalidArgument, "Invalid chat room ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	if err := s.repo.DeleteConversation(ctx, uint(chatRoomID), userID); err != nil {
		s.logger.Errorf("Failed to delete conversation: %v", err)
		return nil, status.Error(codes.Internal, "Failed to delete conversation")
	}

	s.logger.Infof("Conversation deleted: chat_room_id=%d, user_id=%d", chatRoomID, userID)
	return &proto.DeleteConversationResponse{
		Message: "Conversation deleted successfully",
	}, nil
}

func (s *MessagesService) UnsendMessage(ctx context.Context, req *proto.UnsendMessageRequest) (*proto.UnsendMessageResponse, error) {
	s.logger.Debug("Unsending message...")

	if req.MessageId == "" || req.UserId == "" {
		s.logger.Error("Missing required fields")
		return nil, status.Error(codes.InvalidArgument, "Message ID and user ID are required")
	}

	messageID, err := strconv.Atoi(req.MessageId)
	if err != nil {
		s.logger.Errorf("Invalid message ID: %s", req.MessageId)
		return nil, status.Error(codes.InvalidArgument, "Invalid message ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	// Fetch the message to check the creation time
	message, err := s.repo.GetMessageByID(ctx, uint(messageID))
	if err != nil {
		s.logger.Errorf("Failed to fetch message: %v", err)
		return nil, status.Error(codes.NotFound, "Message not found")
	}

	// Check if the message belongs to the requesting user
	if fmt.Sprint(message.UserID) != req.UserId {
		s.logger.Errorf("User %d is not the owner of message %d", userID, messageID)
		return nil, status.Error(codes.PermissionDenied, "Only the message sender can unsend it")
	}

	// Enforce 1-minute unsend limit
	currentTime := time.Now()
	timeDiff := currentTime.Sub(message.CreatedAt)
	if timeDiff > time.Minute {
		s.logger.Errorf("Message %d cannot be unsent: exceeds 1-minute limit", messageID)
		return nil, status.Error(codes.FailedPrecondition, "Message can only be unsent within 1 minute of sending")
	}

	// Update the message to mark as unsent
	if err := s.repo.UnsendMessage(ctx, uint(messageID), userID); err != nil {
		s.logger.Errorf("Failed to unsend message: %v", err)
		return nil, status.Error(codes.Internal, "Failed to unsend message")
	}

	// Broadcast the unsend action to all connected WebSocket clients
	unsentMsg := &proto.Message{
		Id:         req.MessageId,
		UserId:     req.UserId,
		ChatRoomId: fmt.Sprint(message.ChatRoomID),
		Content:    "", // Clear content for unsent messages
		MediaUrls:  nil,
		CreatedAt:  message.CreatedAt.Format(time.RFC3339),
		IsUnsent:   true,
	}
	s.hub.BroadcastMessage(unsentMsg)

	s.logger.Infof("Message unsent: message_id=%d, user_id=%d", messageID, userID)
	return &proto.UnsendMessageResponse{
		Message: "Message unsent successfully",
	}, nil
}

func (s *MessagesService) SearchMessages(ctx context.Context, req *proto.SearchMessagesRequest) (*proto.SearchMessagesResponse, error) {
	s.logger.Debug("Searching messages...")

	if req.ChatRoomId == "" || req.UserId == "" || req.SearchQuery == "" {
		s.logger.Error("Missing required fields")
		return nil, status.Error(codes.InvalidArgument, "Chat room ID, user ID, and search query are required")
	}

	chatRoomID, err := strconv.Atoi(req.ChatRoomId)
	if err != nil {
		s.logger.Errorf("Invalid chat room ID: %s", req.ChatRoomId)
		return nil, status.Error(codes.InvalidArgument, "Invalid chat room ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	messages, err := s.repo.SearchMessages(ctx, uint(chatRoomID), userID, req.SearchQuery)
	if err != nil {
		s.logger.Errorf("Failed to search messages: %v", err)
		return nil, status.Error(codes.Internal, "Failed to search messages")
	}

	protoMessages := make([]*proto.Message, len(messages))
	for i, msg := range messages {
		protoMessages[i] = &proto.Message{
			Id:         fmt.Sprint(msg.ID),
			UserId:     fmt.Sprint(msg.UserID),
			ChatRoomId: fmt.Sprint(msg.ChatRoomID),
			Content:    msg.Content,
			MediaUrls:  msg.MediaURLs,
			CreatedAt:  msg.CreatedAt.Format(time.RFC3339),
			IsRead:     msg.IsRead,
			IsUnsent:   msg.IsUnsent,
		}
	}

	s.logger.Infof("Messages searched: chat_room_id=%d, count=%d, query=%s", chatRoomID, len(messages), req.SearchQuery)
	return &proto.SearchMessagesResponse{
		Messages: protoMessages,
	}, nil
}

func (s *MessagesService) JoinChatRoom(srv proto.MessagesService_JoinChatRoomServer) error {
	s.logger.Debug("Joining chat room for WebSocket...")

	for {
		req, err := srv.Recv()
		if err != nil {
			if err == io.EOF {
				s.logger.Info("Client closed the stream")
				return nil
			}
			s.logger.Errorf("Failed to receive message: %v", err)
			return err
		}

		if req.UserId == "" || req.ChatRoomId == "" {
			s.logger.Error("Missing required fields")
			return status.Error(codes.InvalidArgument, "User ID and chat room ID are required")
		}

		userID, err := strconv.Atoi(req.UserId)
		if err != nil {
			s.logger.Errorf("Invalid user ID: %s", req.UserId)
			return status.Error(codes.InvalidArgument, "Invalid user ID")
		}

		chatRoomID, err := strconv.Atoi(req.ChatRoomId)
		if err != nil {
			s.logger.Errorf("Invalid chat room ID: %s", req.ChatRoomId)
			return status.Error(codes.InvalidArgument, "Invalid chat room ID")
		}

		if req.Content != "" {
			messageID, createdAt, err := s.repo.SaveMessage(srv.Context(), userID, uint(chatRoomID), req.Content, req.MediaUrls)
			if err != nil {
				s.logger.Errorf("Failed to save message: %v", err)
				continue
			}
			msg := &proto.Message{
				Id:         fmt.Sprint(messageID),
				UserId:     fmt.Sprint(userID),
				ChatRoomId: fmt.Sprint(chatRoomID),
				Content:    req.Content,
				MediaUrls:  req.MediaUrls,
				CreatedAt:  createdAt.Format(time.RFC3339),
			}
			// Broadcast via Hub (handled by WebSocket clients)
			s.hub.BroadcastMessage(msg)
			if err := srv.Send(&proto.JoinChatRoomResponse{Message: msg}); err != nil {
				s.logger.Errorf("Failed to send message: %v", err)
				return err
			}
		}
	}
}

func (s *MessagesService) GetUserChatRooms(ctx context.Context, req *proto.GetUserChatRoomsRequest) (*proto.GetUserChatRoomsResponse, error) {
	s.logger.Debug("Fetching user chat rooms...")

	if req.UserId == "" {
		s.logger.Error("Missing user ID")
		return nil, status.Error(codes.InvalidArgument, "User ID is required")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	// Add GetUserChatRooms to repository (example implementation below)
	chatRooms, err := s.repo.GetUserChatRooms(ctx, userID)
	if err != nil {
		s.logger.Errorf("Failed to fetch user chat rooms: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch user chat rooms")
	}

	protoChatRooms := make([]*proto.ChatRoomSummary, len(chatRooms))
	for i, cr := range chatRooms {
		protoChatRooms[i] = &proto.ChatRoomSummary{
			ChatRoomId:      fmt.Sprint(cr.ChatRoomID),
			Name:            cr.Name,
			IsDirectMessage: cr.IsDirectMessage,
			LastMessage:     cr.LastMessage,
			LastMessageAt:   cr.LastMessageAt.Format(time.RFC3339),
			UnreadCount:     int32(cr.UnreadCount),
		}
	}

	s.logger.Infof("User chat rooms fetched: user_id=%d, count=%d", userID, len(chatRooms))
	return &proto.GetUserChatRoomsResponse{
		ChatRooms: protoChatRooms,
	}, nil
}

func (s *MessagesService) GetChatRoomParticipants(ctx context.Context, req *proto.GetChatRoomParticipantsRequest) (*proto.GetChatRoomParticipantsResponse, error) {
	s.logger.Debug("Fetching chat room participants...")

	if req.ChatRoomId == "" || req.UserId == "" {
		s.logger.Error("Missing required fields")
		return nil, status.Error(codes.InvalidArgument, "Chat room ID and user ID are required")
	}

	chatRoomID, err := strconv.Atoi(req.ChatRoomId)
	if err != nil {
		s.logger.Errorf("Invalid chat room ID: %s", req.ChatRoomId)
		return nil, status.Error(codes.InvalidArgument, "Invalid chat room ID")
	}

	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %s", req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	// Check if the user is authorized (e.g., a participant of the chat room)
	participants, err := s.repo.GetChatRoomParticipants(ctx, uint(chatRoomID))
	if err != nil {
		s.logger.Errorf("Failed to fetch participants: %v", err)
		return nil, status.Error(codes.Internal, "Failed to fetch participants")
	}

	// Convert participant IDs to strings for the response
	protoParticipantIDs := make([]string, len(participants))
	for i, pid := range participants {
		protoParticipantIDs[i] = fmt.Sprint(pid)
	}

	// Optional: Verify the requesting user is a participant
	if !contains(participants, userID) {
		s.logger.Errorf("User %d is not a participant of chat room %d", userID, chatRoomID)
		return nil, status.Error(codes.PermissionDenied, "User is not a participant")
	}

	s.logger.Infof("Chat room participants fetched: chat_room_id=%d, count=%d", chatRoomID, len(participants))
	return &proto.GetChatRoomParticipantsResponse{
		ParticipantIds: protoParticipantIDs,
		Message:        "Participants fetched successfully",
	}, nil
}

// Helper function to check if a user ID is in the participant list
func contains(slice []int, item int) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
