package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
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

func (s *UsersService) GoogleLogin(ctx context.Context, req *proto.GoogleLoginRequest) (*proto.GoogleLoginResponse, error) {
	// Validate request
	if req.GoogleId == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "Google ID and email are required")
	}

	// Check if GoogleAuth entry exists
	googleAuth, err := s.repo.GetGoogleAuthByGoogleID(ctx, req.GoogleId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.logger.Errorf("Failed to check GoogleAuth: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to check GoogleAuth: %v", err)
	}

	var user *model.User
	if googleAuth != nil {
		// GoogleAuth entry exists, use the associated user
		user = &googleAuth.User
	} else {
		// Check if a user with this email already exists
		user, err = s.repo.GetUserByEmail(ctx, req.Email)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Errorf("Failed to check user by email: %v", err)
			return nil, status.Errorf(codes.Internal, "Failed to check user by email: %v", err)
		}

		// Parse date of birth (if provided)
		dob := time.Now().AddDate(-20, 0, 0) // Default placeholder
		if req.DateOfBirth != "" {
			parsedDob, err := time.Parse("2006-01-02", req.DateOfBirth)
			if err == nil {
				dob = parsedDob
			}
		}

		// Use provided gender or default
		gender := req.Gender
		if gender == "" {
			gender = "unknown"
		}

		if user == nil {
			reg, err := regexp.Compile(`[^a-zA-Z0-9\s]+`)

			if err != nil {
				s.logger.Errorf("Failed to create user: %v", err)
				return nil, status.Errorf(codes.Internal, "Failed to create user: %v", err)
			}

			cleanedName := reg.ReplaceAllString(req.Name, "")

			// Create a new user with Google profile data
			user = &model.User{
				Name:                 cleanedName,
				Email:                req.Email,
				Username:             s.generateUniqueUsername(ctx, s.repo, req.Email),
				PasswordHash:         "",
				Gender:               gender,
				DateOfBirth:          dob,
				ProfilePictureURL:    req.ProfilePictureUrl,
				RegistrationVerified: true,
				CreatedAt:            time.Now(),
				UpdatedAt:            time.Now(),
			}
			userID, err := s.repo.CreateUser(ctx, user)
			if err != nil {
				s.logger.Errorf("Failed to create user: %v", err)
				return nil, status.Errorf(codes.Internal, "Failed to create user: %v", err)
			}
			user.ID = userID
		}

		// Create GoogleAuth entry to link the user to Google
		googleAuth = &model.GoogleAuth{
			GoogleID:  req.GoogleId,
			UserID:    user.ID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if _, err := s.repo.CreateGoogleAuth(ctx, googleAuth); err != nil {
			s.logger.Errorf("Failed to create GoogleAuth: %v", err)
			return nil, status.Errorf(codes.Internal, "Failed to create GoogleAuth: %v", err)
		}
	}

	// Generate JWT access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": strconv.Itoa(user.ID),
		"exp": time.Now().Add(time.Hour * 1).Unix(),
	})
	accessTokenString, err := accessToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		s.logger.Errorf("Failed to generate access token: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to generate token: %v", err)
	}

	// Generate refresh token
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": strconv.Itoa(user.ID),
		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
	})
	refreshTokenString, err := refreshToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		s.logger.Errorf("Failed to generate refresh token: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to generate refresh token: %v", err)
	}

	s.logger.Debugf("Storing refresh token with the token: %s", refreshTokenString)
	// Store the refresh token in the database
	if err := s.repo.CreateRefreshToken(ctx, user.ID, refreshTokenString, time.Now().Add(time.Hour*24*7)); err != nil {
		s.logger.Errorf("Failed to store refresh token: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to store refresh token: %v", err)
	}

	return &proto.GoogleLoginResponse{
		UserId:       strconv.Itoa(user.ID),
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
	}, nil
}

// Helper function to generate a unique username
func (s *UsersService) generateUniqueUsername(ctx context.Context, repo *repository.UserRepository, email string) string {
	basePrefix := email[:strings.Index(email, "@")]
	attempt := 0

	for {
		var username string
		if attempt == 0 {
			username = basePrefix + "_" + randString(8)
		} else {
			username = basePrefix + "_" + strconv.Itoa(attempt) + "_" + randString(8)
		}

		// Check if the username exists
		_, err := repo.GetUserByUsername(ctx, username)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Username is unique, return it
				return username
			}
			// Log the error but continue trying (this is a fallback in case of database issues)
			s.logger.Errorf("Error checking username availability: %v", err)
		}
		attempt++
		if attempt > 100 { // Prevent infinite loop
			s.logger.Errorf("Failed to generate unique username after 100 attempts for email: %s", email)
			return basePrefix + "_" + randString(8) + "_fallback" // Fallback with a unique suffix
		}
	}
}

func randString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = letters[b[i]%byte(len(letters))]
	}
	return string(b)
}

func (s *UsersService) RegisterUser(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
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

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{

		"sub": strconv.Itoa(user.ID),

		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
	})

	refreshTokenString, err := refreshToken.SignedString([]byte(s.jwtSecret))

	if err != nil {
		s.logger.Error("Failed to generate refresh token: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to generate refresh token")
	}

	if err := s.repo.CreateRefreshToken(ctx, id, refreshTokenString, time.Now().Add(time.Hour*24*7)); err != nil {
		s.logger.Error("Failed to store refresh token: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to store refresh token")
	}

	s.logger.Info("User registered: " + req.Email)
	return &proto.RegisterResponse{UserId: strconv.Itoa(id), AccessToken: accessTokenString, RefreshToken: refreshTokenString, IsVerified: false}, nil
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

	if err := s.repo.CreateRefreshToken(ctx, user.ID, refreshTokenString, time.Now().Add(time.Hour*24*7)); err != nil {
		s.logger.Error("Failed to store refresh token: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to store refresh token")
	}

	s.logger.Info("User logged in: " + req.Email)

	dataComplete := true

	if user.BannerURL == "" || user.SecurityQuestion == "" || user.SecurityAnswerHash == "" || user.PasswordHash == "" {
		dataComplete = false
	}
	return &proto.LoginResponse{AccessToken: accessTokenString, RefreshToken: refreshTokenString, IsVerified: user.RegistrationVerified, UserId: strconv.Itoa(user.ID), DataComplete: dataComplete}, nil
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
			Deactivated:          user.Deactivated,
			IsAdmin:              user.IsAdmin},
		nil
}

func (s *UsersService) VerifySession(ctx context.Context, req *proto.VerifySessionRequest) (*proto.VerifySessionResponse, error) {
	s.logger.Debug("Verifying Session...")

	// Validate request parameters
	if req.AccessToken == "" {
		s.logger.Error("Access token is empty")
		return nil, status.Errorf(codes.InvalidArgument, "access token is required")
	}
	if req.UserId == "" {
		s.logger.Error("User ID is empty")
		return nil, status.Errorf(codes.InvalidArgument, "user ID is required")
	}

	s.logger.Debugf("Received AccessToken: %s, UserId: %s", req.AccessToken, req.UserId)

	// Validate the access token
	s.logger.Debug("Parsing access token...")
	token, err := jwt.Parse(req.AccessToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil {
		s.logger.Errorf("Failed to parse access token: %v", err)
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	if !token.Valid {
		s.logger.Error("Access token is invalid")
		return nil, status.Errorf(codes.Unauthenticated, "invalid token")
	}

	// Extract user ID from token claims
	s.logger.Debug("Extracting user ID from token claims...")
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		s.logger.Error("Invalid token claims")
		return nil, status.Errorf(codes.Unauthenticated, "invalid token claims")
	}
	sub, ok := claims["sub"].(string)
	if !ok {
		s.logger.Errorf("Invalid user ID in token claims: claims=%v", claims)
		return nil, status.Errorf(codes.Unauthenticated, "invalid user ID in token")
	}

	// Compare user ID from token with request
	if sub != req.UserId {
		s.logger.Errorf("Token user ID (%s) does not match request user ID (%s)", sub, req.UserId)
		return nil, status.Errorf(codes.Unauthenticated, "token does not match user ID")
	}

	// Convert user ID to integer
	s.logger.Debug("Converting user ID to integer...")
	id, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Failed to convert user ID to integer: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "failed to convert user ID: %v", err)
	}

	// Fetch user from database
	s.logger.Debugf("Fetching user with ID %d from database...", id)
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Errorf("User not found for ID %d", id)
			return nil, status.Errorf(codes.NotFound, "user not found")
		}
		s.logger.Errorf("Failed to fetch user from database: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to fetch user: %v", err)
	}

	// Determine if user data is complete
	dataComplete := true
	if user.BannerURL == "" || user.SecurityQuestion == "" || user.SecurityAnswerHash == "" || user.PasswordHash == "" {
		dataComplete = false
	}

	s.logger.Debug("Verified!")
	return &proto.VerifySessionResponse{
		IsValid:      true,
		DataComplete: dataComplete,
	}, nil
}

func (s *UsersService) RefreshToken(ctx context.Context, req *proto.RefreshTokenRequest) (*proto.RefreshTokenResponse, error) {
	s.logger.Debug("Refreshing Token...")

	refreshToken := req.RefreshToken
	if refreshToken == "" {
		s.logger.Debug("Refresh token is empty, returning invalid argument error")
		return nil, status.Errorf(codes.InvalidArgument, "refresh token is required")
	}

	s.logger.Debug("Fetching refresh token record...")
	refreshTokenRecord, err := s.repo.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.logger.Debug("Refresh token not found in database")
			return nil, status.Errorf(codes.Unauthenticated, "invalid or expired refresh token")
		}
		s.logger.Errorf("Database error while fetching refresh token: %s", err)
		return nil, status.Errorf(codes.Internal, "database error: %v", err)
	}
	s.logger.Debugf("Refresh token record fetched successfully: %s", refreshTokenRecord.Token)

	s.logger.Debug("Generating new access token...")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": fmt.Sprintf("%d", refreshTokenRecord.UserID), // Explicitly format as string
		"exp": time.Now().Add(time.Hour).Unix(),
	})

	// Since s.jwtSecret is a string, convert it directly to []byte
	key := []byte(s.jwtSecret)
	accessToken, err := token.SignedString(key)
	if err != nil {
		s.logger.Errorf("Failed to generate access token: %s", err)
		return nil, status.Errorf(codes.Internal, "failed to generate access token: %v", err)
	}
	s.logger.Debugf("Access token generated successfully: %s", accessToken)

	s.logger.Debug("Generating new refresh token...")
	// Generate refresh token
	newRefreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": strconv.Itoa(refreshTokenRecord.UserID),
		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
	})
	newRefreshTokenString, err := newRefreshToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		s.logger.Errorf("Failed to generate refresh token: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to generate refresh token: %v", err)
	}

	s.logger.Debugf("Updating refresh token with the token: %s", newRefreshTokenString)

	if err := s.repo.UpdateRefreshToken(ctx, refreshToken, newRefreshTokenString, time.Now().Add(24*7*time.Hour)); err != nil {
		s.logger.Errorf("Failed to update refresh token in database: %s", err)
		return nil, status.Errorf(codes.Internal, "failed to update refresh token: %v", err)
	}
	s.logger.Debug("Refresh token updated successfully")

	s.logger.Debug("Refreshed Successfully!")
	return &proto.RefreshTokenResponse{AccessToken: accessToken, RefreshToken: newRefreshTokenString}, nil
}

func (s *UsersService) CompleteGoogleUserData(ctx context.Context, req *proto.CompleteGoogleUserDataRequest) (*proto.CompleteGoogleUserDataResponse, error) {
	if req.BannerUrl == "" || req.Password == "" || req.SecurityQuestion == "" || req.SecurityAnswer == "" {
		s.logger.Error("Missing required fields in CompleteGoogleUserDataRequest")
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

	userId, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Error("Failed to convert id: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to convert id")
	}

	user, err := s.repo.GetUserByID(ctx, userId)

	if err != nil {
		s.logger.Error("User not found: " + err.Error())
		return nil, status.Error(codes.Internal, "User not found!")
	}

	user.BannerURL = req.BannerUrl
	user.PasswordHash = string(passwordHash)
	user.SecurityQuestion = req.SecurityQuestion
	user.SecurityAnswerHash = string(securityAnswerHash)

	s.repo.UpdateUser(ctx, user)

	return &proto.CompleteGoogleUserDataResponse{
		Success: true,
	}, nil
}

// GetUserByToken implements the GetUserByToken method for the UsersService
func (s *UsersService) GetUserById(ctx context.Context, req *proto.GetUserByIdRequest) (*proto.GetUserByIdResponse, error) {
	intId, _ := strconv.Atoi(req.UserId)

	user, err := s.repo.GetUserByID(ctx, intId)

	if err != nil {
		s.logger.Error("Failed to retrieve user: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to retrieve user")
	}

	createdAtStr := user.CreatedAt.Format(time.RFC3339)
	dateOfBirthStr := user.DateOfBirth.Format(time.RFC3339) // Assuming DateOfBirth is a time.Time field

	return &proto.GetUserByIdResponse{
		UserId:               strconv.Itoa(user.ID),
		Name:                 user.Name,
		Username:             user.Username,
		Email:                user.Email,
		ProfilePictureUrl:    user.ProfilePictureURL,
		BannerUrl:            user.BannerURL,
		Bio:                  user.Bio,
		RegistrationVerified: user.RegistrationVerified,
		IsBanned:             user.IsBanned,
		IsPremium:            user.IsPremium,
		IsPrivate:            user.IsPrivate,
		Deactivated:          user.Deactivated,
		IsAdmin:              user.IsAdmin,
		CreatedAt:            createdAtStr,
		DateOfBirth:          dateOfBirthStr, // New field
		Gender:               user.Gender,    // New field, assuming Gender is a string
	}, nil
}

func (s *UsersService) GetFollowers(ctx context.Context, req *proto.GetFollowersRequest) (*proto.GetFollowersResponse, error) {
	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	followers, err := s.repo.GetFollowers(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to get followers: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to get followers")
	}

	var followerInfos []*proto.UserInfo
	for _, follower := range followers {
		followerInfos = append(followerInfos, &proto.UserInfo{
			UserId:            strconv.Itoa(follower.ID),
			Name:              follower.Name,
			Username:          follower.Username,
			ProfilePictureUrl: follower.ProfilePictureURL,
		})
	}

	return &proto.GetFollowersResponse{Followers: followerInfos}, nil
}

func (s *UsersService) GetFollowing(ctx context.Context, req *proto.GetFollowingRequest) (*proto.GetFollowingResponse, error) {
	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	following, err := s.repo.GetFollowing(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to get following: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to get following")
	}

	var followingInfos []*proto.UserInfo
	for _, user := range following {
		followingInfos = append(followingInfos, &proto.UserInfo{
			UserId:            strconv.Itoa(user.ID),
			Name:              user.Name,
			Username:          user.Username,
			ProfilePictureUrl: user.ProfilePictureURL,
		})
	}

	return &proto.GetFollowingResponse{Following: followingInfos}, nil
}

func (s *UsersService) FollowUser(ctx context.Context, req *proto.FollowUserRequest) (*proto.FollowUserResponse, error) {
	followerID, err := strconv.Atoi(req.FollowerId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid follower ID")
	}
	followingID, err := strconv.Atoi(req.FollowingId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid following ID")
	}

	if followerID == followingID {
		return nil, status.Error(codes.InvalidArgument, "Cannot follow yourself")
	}

	if err := s.repo.FollowUser(ctx, followerID, followingID); err != nil {
		s.logger.Error("Failed to follow user: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to follow user")
	}

	return &proto.FollowUserResponse{Success: true, Message: "Followed user successfully"}, nil
}

func (s *UsersService) UnfollowUser(ctx context.Context, req *proto.UnfollowUserRequest) (*proto.UnfollowUserResponse, error) {
	followerID, err := strconv.Atoi(req.FollowerId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid follower ID")
	}
	followingID, err := strconv.Atoi(req.FollowingId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid following ID")
	}

	if err := s.repo.UnfollowUser(ctx, followerID, followingID); err != nil {
		s.logger.Error("Failed to unfollow user: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to unfollow user")
	}

	return &proto.UnfollowUserResponse{Success: true, Message: "Unfollowed user successfully"}, nil
}

func (s *UsersService) CheckFollowStatus(ctx context.Context, req *proto.CheckFollowStatusRequest) (*proto.CheckFollowStatusResponse, error) {
	s.logger.Debug("Accepted Follower ID: " + req.FollowerId)
	s.logger.Debug("Accepted Following ID: " + req.FollowerId)
	followerID, err := strconv.Atoi(req.FollowerId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid follower ID")
	}
	followingID, err := strconv.Atoi(req.FollowingId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid following ID")
	}

	isFollowing, err := s.repo.CheckFollowStatus(ctx, followerID, followingID)
	if err != nil {
		s.logger.Error("Failed to check follow status: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to check follow status")
	}

	return &proto.CheckFollowStatusResponse{IsFollowing: isFollowing, Message: "Follow status checked"}, nil
}

func (s *UsersService) GetUserByUsername(ctx context.Context, req *proto.GetUserByUsernameRequest) (*proto.GetUserByUsernameResponse, error) {
	if req.Username == "" {
		return nil, status.Error(codes.InvalidArgument, "Username is required")
	}

	user, err := s.repo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "User not found")
		}
		s.logger.Errorf("Failed to get user by username: %v", err)
		return nil, status.Error(codes.Internal, "Failed to get user")
	}

	createdAtStr := user.CreatedAt.Format(time.RFC3339)

	return &proto.GetUserByUsernameResponse{
		UserId:               strconv.Itoa(user.ID),
		Name:                 user.Name,
		Username:             user.Username,
		Email:                user.Email,
		ProfilePictureUrl:    user.ProfilePictureURL,
		BannerUrl:            user.BannerURL,
		Bio:                  user.Bio,
		IsBanned:             user.IsBanned,
		IsPremium:            user.IsPremium,
		IsPrivate:            user.IsPrivate,
		IsVerified:           user.RegistrationVerified,
		RegistrationVerified: user.RegistrationVerified,
		Deactivated:          user.Deactivated,
		IsAdmin:              user.IsAdmin,
		CreatedAt:            createdAtStr,
	}, nil
}

// New method: SearchUsers
func (s *UsersService) SearchUsers(ctx context.Context, req *proto.SearchUsersRequest) (*proto.SearchUsersResponse, error) {
	if req.Query == "" {
		return nil, status.Error(codes.InvalidArgument, "Query is required")
	}

	users, err := s.repo.SearchUsers(ctx, req.Query)
	if err != nil {
		s.logger.Errorf("Failed to search users: %v", err)
		return nil, status.Error(codes.Internal, "Failed to search users")
	}

	var userInfos []*proto.UserInfo
	for _, user := range users {
		userInfos = append(userInfos, &proto.UserInfo{
			UserId:            strconv.Itoa(user.ID),
			Name:              user.Name,
			Username:          user.Username,
			ProfilePictureUrl: user.ProfilePictureURL,
		})
	}

	return &proto.SearchUsersResponse{
		Users: userInfos,
	}, nil
}

func (s *UsersService) GetTopUsersByFollowers(ctx context.Context, req *proto.GetTopUsersByFollowersRequest) (*proto.GetTopUsersByFollowersResponse, error) {
	// Validate the limit
	limit := int(req.Limit)
	if limit <= 0 || limit > 100 { // Cap the limit to prevent abuse
		limit = 10 // Default limit
	}

	// Fetch top users from the repository
	users, err := s.repo.GetTopUsersByFollowers(ctx, limit)
	if err != nil {
		s.logger.Errorf("Failed to get top users by followers: %v", err)
		return nil, status.Error(codes.Internal, "Failed to get top users by followers")
	}

	// Convert to proto UserInfo format
	var userInfos []*proto.UserInfo
	for _, user := range users {
		userInfos = append(userInfos, &proto.UserInfo{
			UserId:            strconv.Itoa(user.ID),
			Name:              user.Name,
			Username:          user.Username,
			ProfilePictureUrl: user.ProfilePictureURL,
		})
	}

	return &proto.GetTopUsersByFollowersResponse{
		Users: userInfos,
	}, nil
}

func (s *UsersService) UpdateUserProfile(ctx context.Context, req *proto.UpdateUserProfileRequest) (*proto.UpdateUserProfileResponse, error) {
	// Validate required fields
	if req.UserId == "" || req.Name == "" || req.Username == "" || req.Email == "" || req.Gender == "" || req.DateOfBirth == "" {
		s.logger.Error("Missing required fields in UpdateUserProfileRequest")
		return nil, status.Error(codes.InvalidArgument, "Missing required fields")
	}

	// Parse user ID
	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		s.logger.Errorf("Invalid user ID: %v", err)
		return nil, status.Error(codes.InvalidArgument, "Invalid user ID")
	}

	// Fetch existing user
	existingUser, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		s.logger.Errorf("User not found: %v", err)
		return nil, status.Error(codes.NotFound, "User not found")
	}

	// Check for email conflict (ignore if same as current user)
	if req.Email != existingUser.Email {
		userByEmail, err := s.repo.GetUserByEmail(ctx, req.Email)
		if err == nil && userByEmail.ID != userID {
			s.logger.Errorf("Email already in use: %s", req.Email)
			return nil, status.Error(codes.AlreadyExists, "Email already in use")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Errorf("Failed to check email availability: %v", err)
			return nil, status.Error(codes.Internal, "Failed to check email availability")
		}
	}

	// Check for username conflict (ignore if same as current user)
	if req.Username != existingUser.Username {
		userByUsername, err := s.repo.GetUserByUsername(ctx, req.Username)
		if err == nil && userByUsername.ID != userID {
			s.logger.Errorf("Username already in use: %s", req.Username)
			return nil, status.Error(codes.AlreadyExists, "Username already in use")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Errorf("Failed to check username availability: %v", err)
			return nil, status.Error(codes.Internal, "Failed to check username availability")
		}
	}

	// Parse date of birth
	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		s.logger.Error("Invalid date of birth format: " + err.Error())
		return nil, status.Error(codes.InvalidArgument, "Invalid date of birth format")
	}

	// Update user with new data, retaining existing values if not provided
	existingUser.Name = req.Name
	existingUser.Username = req.Username
	existingUser.Email = req.Email
	if req.Password != "" {
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			s.logger.Error("Failed to hash password: " + err.Error())
			return nil, status.Error(codes.Internal, "Failed to hash password")
		}
		existingUser.PasswordHash = string(passwordHash)
	}
	existingUser.Gender = req.Gender
	existingUser.DateOfBirth = dob
	// Only update ProfilePictureURL and BannerURL if new values are provided
	if req.ProfilePictureUrl != "" {
		existingUser.ProfilePictureURL = req.ProfilePictureUrl
	}
	if req.BannerUrl != "" {
		existingUser.BannerURL = req.BannerUrl
	}
	existingUser.UpdatedAt = time.Now()

	// Update user in repository
	if err := s.repo.UpdateUser(ctx, existingUser); err != nil {
		s.logger.Errorf("Failed to update user: %v", err)
		return nil, status.Error(codes.Internal, "Failed to update user")
	}

	s.logger.Infof("User profile updated successfully: user_id=%d", userID)
	return &proto.UpdateUserProfileResponse{
		Success: true,
		Message: "Profile updated successfully",
	}, nil
}

func (s *UsersService) ExploreUsers(ctx context.Context, req *proto.ExploreUsersRequest) (*proto.ExploreUsersResponse, error) {
	// Validate request
	if req.Query == "" {
		return nil, status.Error(codes.InvalidArgument, "Query is required")
	}

	var users []*model.User
	var err error
	var nextPageToken string
	var totalItems int64
	var paginationResponse *proto.UsersPaginationResponse

	if req.Limit > 0 {
		// Simple limit-based fetch
		users, err = s.repo.ExploreUsers(ctx, req.Query, int(req.Limit))
		if err != nil {
			s.logger.Errorf("Failed to explore users: %v", err)
			return nil, status.Error(codes.Internal, "Failed to explore users")
		}
		totalItems = int64(len(users)) // Approximate total for limit case
	} else if req.Pagination != nil || req.NextPageToken != "" {
		// Pagination-based fetch
		page := req.Pagination.Page
		pageSize := req.Pagination.PageSize
		// Validate page size
		validPageSizes := []int32{25, 30, 35}
		if !contains(validPageSizes, pageSize) {
			return nil, status.Error(codes.InvalidArgument, "Page size must be 25, 30, or 35")
		}
		if page < 1 {
			return nil, status.Error(codes.InvalidArgument, "Page must be at least 1")
		}

		users, nextPageToken, totalItems, err = s.repo.ExploreUsersWithPagination(ctx, req.Query, int(page), int(pageSize), req.NextPageToken)
		if err != nil {
			s.logger.Errorf("Failed to explore users with pagination: %v", err)
			return nil, status.Error(codes.Internal, "Failed to explore users")
		}

		// Calculate total pages for pagination response
		totalPages := (totalItems + int64(pageSize) - 1) / int64(pageSize)
		paginationResponse = &proto.UsersPaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			TotalPages: int32(totalPages),
			TotalItems: totalItems,
		}
	}

	s.logger.Debugf("Found %d users with query '%s'", len(users), req.Query)

	var userInfos []*proto.UserInfo
	for _, user := range users {
		userInfos = append(userInfos, &proto.UserInfo{
			UserId:            strconv.Itoa(user.ID),
			Name:              user.Name,
			Username:          user.Username,
			ProfilePictureUrl: user.ProfilePictureURL,
		})
	}

	return &proto.ExploreUsersResponse{
		Users:         userInfos,
		NextPageToken: nextPageToken,
		Pagination:    paginationResponse,
	}, nil
}

// Helper function to check if a value is in a slice
func contains(slice []int32, val int32) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}
