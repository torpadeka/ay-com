// users-service/service/users_service.go
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/torpadeka/ay-com/users-service/internal/logger"
	"github.com/torpadeka/ay-com/users-service/internal/model"
	"github.com/torpadeka/ay-com/users-service/internal/rabbitmq"
	"github.com/torpadeka/ay-com/users-service/internal/repository"
	"github.com/torpadeka/ay-com/users-service/proto"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type UsersService struct {
	proto.UnimplementedUsersServiceServer
	repo      *repository.UserRepository
	logger    *logger.Logger
	jwtSecret string
	rabbitMQ  *rabbitmq.RabbitMQClient // Add RabbitMQ client
}

func NewUserService(repo *repository.UserRepository, logger *logger.Logger, jwtSecret, rabbitMQURL, rabbitMQQueue string) (*UsersService, error) {
	rabbitMQClient, err := rabbitmq.NewRabbitMQClient(rabbitMQURL, rabbitMQQueue, logger)
	if err != nil {
		logger.Error("Failed to initialize RabbitMQ client: " + err.Error())
		return nil, err
	}

	return &UsersService{
		repo:      repo,
		logger:    logger,
		jwtSecret: jwtSecret,
		rabbitMQ:  rabbitMQClient,
	}, nil
}

// Define a struct for the email message
type EmailMessage struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (s *UsersService) RegisterUser(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
	// Validate request (simplified)
	if req.Name == "" || req.Email == "" || req.Password == "" {
		s.logger.Error("Missing required fields in RegisterRequest")
		return nil, status.Error(codes.InvalidArgument, "Missing required fields")
	}

	// Hash password with salt
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("Failed to hash password: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to hash password")
	}

	// Hash security answer
	securityAnswerHash, err := bcrypt.GenerateFromPassword([]byte(req.SecurityAnswer), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("Failed to hash security answer: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to hash security answer")
	}

	// Generate verification code
	codeBytes := make([]byte, 3)
	_, err = rand.Read(codeBytes)
	if err != nil {
		s.logger.Error("Failed to generate verification code: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to generate verification code")
	}
	verificationCode := hex.EncodeToString(codeBytes)

	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		s.logger.Error("Invalid date of birth format: " + err.Error())
		return nil, status.Error(codes.InvalidArgument, "Invalid date of birth format")
	}

	user := &model.User{
		Name:                 req.Name,
		Username:             req.Username,
		Email:                req.Email,
		PasswordHash:         string(passwordHash),
		Gender:               req.Gender,
		DateOfBirth:          dob,
		ProfilePictureURL:    req.ProfilePictureUrl,
		BannerURL:            req.BannerUrl,
		SecurityQuestion:     req.SecurityQuestion,
		SecurityAnswerHash:   string(securityAnswerHash),
		RegistrationVerified: false,
		NewsletterSubscribed: req.NewsletterSubscribed,
	}

	id, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		s.logger.Error("Failed to create user: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to create user")
	}

	// Store the verification code in the VerificationCode table
	verification := &model.VerificationCode{
		UserID:    id,
		Code:      verificationCode,
		Used:      false,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	if err := s.repo.CreateVerificationCode(ctx, verification); err != nil {
		s.logger.Error("Failed to store verification code: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to store verification code")
	}

	// Publish verification code email to RabbitMQ
	subject := "AY.com - Your Verification Code"
	body := "Hello " + req.Name + ",\n\n" +
		"Thank you for registering with AY.com! Your verification code is:\n\n" +
		verificationCode + "\n\n" +
		"This code is valid for 5 minutes. Please enter it on the registration page to verify your account.\n\n" +
		"Best regards,\nThe AY.com Team"
	emailMessage := EmailMessage{
		To:      req.Email,
		Subject: subject,
		Body:    body,
	}
	if err := s.rabbitMQ.Publish(emailMessage); err != nil {
		// Log the error but don't fail the registration (user can request a new code)
		s.logger.Error("Failed to publish verification email to RabbitMQ: " + err.Error())
	}

	// Generate JWT access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": strconv.Itoa(user.ID),
		"exp": time.Now().Add(time.Hour * 1).Unix(),
	})
	accessTokenString, err := accessToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		s.logger.Error("Failed to generate access token: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to generate access token")
	}

	s.logger.Info("User registered: " + req.Email)
	return &proto.RegisterResponse{UserId: strconv.Itoa(id), AccessToken: accessTokenString}, nil
}

func (s *UsersService) LoginUser(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		s.logger.Error("User not found: " + req.Email)
		return nil, status.Error(codes.NotFound, "User not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		s.logger.Error("Invalid password for user: " + req.Email)
		return nil, status.Error(codes.Unauthenticated, "Invalid password")
	}

	// Generate JWT access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": strconv.Itoa(user.ID),
		"exp": time.Now().Add(time.Hour * 1).Unix(),
	})
	accessTokenString, err := accessToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		s.logger.Error("Failed to generate access token: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to generate access token")
	}

	// Generate refresh token
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{

		"sub": strconv.Itoa(user.ID),

		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
	})

	refreshTokenString, err := refreshToken.SignedString([]byte(s.jwtSecret))

	if err != nil {

		s.logger.Error("Failed to generate refresh token: " + err.Error())

		return nil, status.Error(codes.Internal, "Failed to generate refresh token")

	}

	s.logger.Info("User logged in: " + req.Email)
	return &proto.LoginResponse{AccessToken: accessTokenString, RefreshToken: refreshTokenString, IsVerified: user.RegistrationVerified}, nil
}

func (s *UsersService) VerifyUser(ctx context.Context, req *proto.VerifyRequest) (*proto.VerifyResponse, error) {
	// Query the verification code using the repository
	verificationCode, err := s.repo.GetVerificationCode(ctx, req.UserId, req.VerificationCode, false, time.Now())
	if err != nil {
		s.logger.Error("Invalid or expired verification code: " + err.Error())
		return &proto.VerifyResponse{
			Success: false,
			Message: "Invalid or expired verification code",
		}, nil
	}

	// Mark the code as used
	verificationCode.Used = true
	if err := s.repo.UpdateVerificationCode(ctx, verificationCode); err != nil {
		s.logger.Error("Failed to update verification code: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to update verification code")
	}

	// Fetch the user
	id, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Error("Invalid user ID: " + req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		s.logger.Error("User not found: " + req.UserId)
		return nil, status.Error(codes.NotFound, "User not found")
	}

	// Mark the user as verified
	user.RegistrationVerified = true
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		s.logger.Error("Failed to update user: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to update user")
	}

	// Delete the verification code after successful verification
	if err := s.repo.DeleteVerificationCode(ctx, verificationCode.ID); err != nil {
		s.logger.Error("Failed to delete verification code: " + err.Error())
		// Log the error but don't fail the verification (user is already verified)
	}

	// Publish registration success email to RabbitMQ
	subject := "AY.com - Registration Successful"
	body := "Hello " + user.Name + ",\n\n" +
		"Congratulations! Your registration with AY.com has been successfully completed.\n\n" +
		"You can now log in to your account and start exploring the platform.\n\n" +
		"Best regards,\nThe AY.com Team"
	emailMessage := EmailMessage{
		To:      user.Email,
		Subject: subject,
		Body:    body,
	}
	if err := s.rabbitMQ.Publish(emailMessage); err != nil {
		// Log the error but don't fail the verification
		s.logger.Error("Failed to publish registration success email to RabbitMQ: " + err.Error())
	}

	s.logger.Info("User verified successfully: " + user.Email)
	return &proto.VerifyResponse{
		Success: true,
		Message: "User verified successfully",
	}, nil
}

func (s *UsersService) ResendVerificationCode(ctx context.Context, req *proto.ResendRequest) (*proto.ResendResponse, error) {
	// Fetch the user
	id, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Error("Invalid user ID: " + req.UserId)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		s.logger.Error("User not found: " + req.UserId)
		return nil, status.Error(codes.NotFound, "User not found")
	}
	if user.RegistrationVerified {
		s.logger.Error("User already verified: " + user.Email)
		return nil, status.Error(codes.InvalidArgument, "User already verified")
	}

	// Delete existing unused verification codes for the user
	if err := s.repo.DeleteUnusedVerificationCodes(ctx, id); err != nil {
		s.logger.Error("Failed to delete existing verification codes: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to delete existing verification codes")
	}

	// Generate a new verification code
	codeBytes := make([]byte, 3)
	_, err = rand.Read(codeBytes)
	if err != nil {
		s.logger.Error("Failed to generate verification code: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to generate verification code")
	}
	verificationCode := hex.EncodeToString(codeBytes)

	// Store the new verification code
	verification := &model.VerificationCode{
		UserID:    id,
		Code:      verificationCode,
		Used:      false,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	if err := s.repo.CreateVerificationCode(ctx, verification); err != nil {
		s.logger.Error("Failed to store verification code: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to store verification code")
	}

	// Publish the new verification code email to RabbitMQ
	subject := "AY.com - Your New Verification Code"
	body := "Hello " + user.Name + ",\n\n" +
		"We have generated a new verification code for your AY.com registration:\n\n" +
		verificationCode + "\n\n" +
		"This code is valid for 5 minutes. Please enter it on the registration page to verify your account.\n\n" +
		"Best regards,\nThe AY.com Team"
	emailMessage := EmailMessage{
		To:      user.Email,
		Subject: subject,
		Body:    body,
	}
	if err := s.rabbitMQ.Publish(emailMessage); err != nil {
		s.logger.Error("Failed to publish verification email to RabbitMQ: " + err.Error())
		return &proto.ResendResponse{
			Success: false,
			Message: "Failed to send verification email",
		}, nil
	}

	s.logger.Info("Verification code resent to: " + user.Email)
	return &proto.ResendResponse{
		Success:          true,
		Message:          "Verification code resent successfully",
		VerificationCode: verificationCode, // For development/testing
	}, nil
}

func (s *UsersService) CheckAvailability(ctx context.Context, req *proto.CheckAvailabilityRequest) (*proto.CheckAvailabilityResponse, error) {
	resp := &proto.CheckAvailabilityResponse{
		EmailAvailable:    true,
		UsernameAvailable: true,
	}

	// Check email availability
	if req.Email != "" {
		user, err := s.repo.GetUserByEmail(ctx, req.Email)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Errorf("Failed to check email availability: %v", err)
			return nil, status.Error(codes.Internal, "Failed to check email availability")
		}
		if user != nil {
			resp.EmailAvailable = false
		}
	}

	// Check username availability
	if req.Username != "" {
		user, err := s.repo.GetUserByUsername(ctx, req.Username)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Errorf("Failed to check username availability: %v", err)
			return nil, status.Error(codes.Internal, "Failed to check username availability")
		}
		if user != nil {
			resp.UsernameAvailable = false
		}
	}

	return resp, nil
}

func (s *UsersService) GetSecurityQuestion(ctx context.Context, req *proto.GetSecurityQuestionRequest) (*proto.GetSecurityQuestionResponse, error) {
	// Validate request
	if req.Email == "" {
		s.logger.Error("Missing email in GetSecurityQuestionRequest")
		return nil, status.Error(codes.InvalidArgument, "Email is required")
	}

	s.logger.Infof("Retrieving security question for email: %s", req.Email)

	// Find the user by email
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warningf("User not found for email: %s", req.Email)
			return &proto.GetSecurityQuestionResponse{
				Success:          false,
				SecurityQuestion: "",
				Message:          "Email not registered",
			}, nil
		}
		s.logger.Errorf("Failed to retrieve user by email: %v", err)
		return nil, status.Error(codes.Internal, "Failed to retrieve user")
	}

	// Check if the user is banned
	if user.IsBanned {
		s.logger.Warningf("Banned user attempted to retrieve security question: email=%s", req.Email)
		return &proto.GetSecurityQuestionResponse{
			Success:          false,
			SecurityQuestion: "",
			Message:          "Account is banned",
		}, nil
	}

	// Check if security question exists
	if user.SecurityQuestion == "" {
		s.logger.Errorf("Security question not set for user: email=%s", req.Email)
		return nil, status.Error(codes.FailedPrecondition, "Security question not set for this user")
	}

	return &proto.GetSecurityQuestionResponse{
		Success:          true,
		SecurityQuestion: user.SecurityQuestion,
		Message:          "Security question retrieved successfully",
	}, nil
}

func (s *UsersService) ValidateSecurityAnswer(ctx context.Context, req *proto.ValidateSecurityAnswerRequest) (*proto.ValidateSecurityAnswerResponse, error) {
	// Validate request
	if req.Email == "" || req.Answer == "" {
		s.logger.Error("Missing email or answer in ValidateSecurityAnswerRequest")
		return nil, status.Error(codes.InvalidArgument, "Email and answer are required")
	}

	s.logger.Infof("Validating security answer for email: %s", req.Email)

	// Find the user by email
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warningf("User not found for email: %s", req.Email)
			return &proto.ValidateSecurityAnswerResponse{
				Success: false,
				Message: "Email not registered",
			}, nil
		}
		s.logger.Errorf("Failed to retrieve user by email: %v", err)
		return nil, status.Error(codes.Internal, "Failed to retrieve user")
	}

	// Check if the user is banned
	if user.IsBanned {
		s.logger.Warningf("Banned user attempted to validate security answer: email=%s", req.Email)
		return &proto.ValidateSecurityAnswerResponse{
			Success: false,
			Message: "Account is banned",
		}, nil
	}

	// Check if security answer hash exists
	if user.SecurityAnswerHash == "" {
		s.logger.Errorf("Security answer hash not set for user: email=%s", req.Email)
		return nil, status.Error(codes.FailedPrecondition, "Security answer not set for this user")
	}

	// Compare the provided answer with the stored hash
	err = bcrypt.CompareHashAndPassword([]byte(user.SecurityAnswerHash), []byte(req.Answer))
	if err != nil {
		s.logger.Warningf("Invalid security answer for email: %s", req.Email)
		return &proto.ValidateSecurityAnswerResponse{
			Success: false,
			Message: "Incorrect security answer",
		}, nil
	}

	s.logger.Infof("Security answer validated successfully for email: %s", req.Email)
	return &proto.ValidateSecurityAnswerResponse{
		Success: true,
		Message: "Security answer validated successfully",
	}, nil
}

func (s *UsersService) ResetPassword(ctx context.Context, req *proto.ResetPasswordRequest) (*proto.ResetPasswordResponse, error) {
	// Validate request
	if req.Email == "" || req.NewPassword == "" {
		s.logger.Error("Missing email or new password in ResetPasswordRequest")
		return nil, status.Error(codes.InvalidArgument, "Email and new password are required")
	}

	s.logger.Infof("Resetting password for email: %s", req.Email)

	// Find the user by email
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warningf("User not found for email: %s", req.Email)
			return &proto.ResetPasswordResponse{
				Success: false,
				Message: "Email not registered",
			}, nil
		}
		s.logger.Errorf("Failed to retrieve user by email: %v", err)
		return nil, status.Error(codes.Internal, "Failed to retrieve user")
	}

	// Check if the user is banned
	if user.IsBanned {
		s.logger.Warningf("Banned user attempted to reset password: email=%s", req.Email)
		return &proto.ResetPasswordResponse{
			Success: false,
			Message: "Account is banned",
		}, nil
	}

	// Validate that the new password is different from the old one
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.NewPassword))
	if err == nil { // If the new password matches the old one
		s.logger.Warningf("New password matches old password for email: %s", req.Email)
		return &proto.ResetPasswordResponse{
			Success: false,
			Message: "New password cannot be the same as the old password",
		}, nil
	}

	// Hash the new password
	newPasswordHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Errorf("Failed to hash new password for email: %s, error: %v", req.Email, err)
		return nil, status.Error(codes.Internal, "Failed to hash new password")
	}

	// Update the user's password
	user.PasswordHash = string(newPasswordHash)
	user.UpdatedAt = time.Now()
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		s.logger.Errorf("Failed to update password for email: %s, error: %v", req.Email, err)
		return nil, status.Error(codes.Internal, "Failed to update password")
	}

	// Publish password reset confirmation email to RabbitMQ
	subject := "AY.com - Password Reset Successful"
	body := "Hello " + user.Name + ",\n\n" +
		"Your password has been successfully reset.\n\n" +
		"If you did not initiate this request, please contact our support team immediately.\n\n" +
		"Best regards,\nThe AY.com Team"
	emailMessage := EmailMessage{
		To:      user.Email,
		Subject: subject,
		Body:    body,
	}
	if err := s.rabbitMQ.Publish(emailMessage); err != nil {
		s.logger.Errorf("Failed to publish password reset confirmation email to RabbitMQ: %v", err)
		// Log the error but don't fail the request
	}

	s.logger.Infof("Password reset successfully for email: %s", req.Email)
	return &proto.ResetPasswordResponse{
		Success: true,
		Message: "Password reset successfully",
	}, nil
}

// GetUserByToken implements the GetUserByToken method for the UsersService
func (s *UsersService) GetUserByToken(ctx context.Context, req *proto.GetUserByTokenRequest) (*proto.GetUserResponse, error) {
	// Validate the JWT token
	token, err := jwt.Parse(req.Token, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid token: %v", err)
	}

	// Extract user ID from token claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid token claims")
	}
	id, ok := claims["sub"].(string)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid user ID in token")
	}

	intId, _ := strconv.Atoi(id)

	user, err := s.repo.GetUserByID(ctx, intId)

	if err != nil {
		s.logger.Error("Failed to retrieve user: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to retrieve user")
	}

	return &proto.GetUserResponse{
			UserId: strconv.Itoa(user.ID),
			Name:   user.Name, Username: user.Username,
			Email:                user.Email,
			ProfilePictureUrl:    user.ProfilePictureURL,
			BannerUrl:            user.BannerURL,
			Bio:                  user.Bio,
			RegistrationVerified: user.RegistrationVerified,
			IsBanned:             user.IsBanned,
			IsPremium:            user.IsPremium,
			IsPrivate:            user.IsPrivate,
			IsVerified:           user.IsVerified},
		nil
}
