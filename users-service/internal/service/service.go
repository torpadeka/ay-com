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
	"github.com/torpadeka/ay-com/users-service/internal/repository"
	"github.com/torpadeka/ay-com/users-service/proto"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gopkg.in/gomail.v2"
	"gorm.io/gorm"
)

type UsersService struct {
	proto.UnimplementedUsersServiceServer
	repo         *repository.UserRepository
	logger       *logger.Logger
	jwtSecret    string
	smtpHost     string // Add SMTP configuration
	smtpPort     int
	smtpUsername string
	smtpPassword string
}

func NewUserService(repo *repository.UserRepository, logger *logger.Logger, jwtSecret, smtpHost string, smtpPort int, smtpUsername, smtpPassword string) *UsersService {
	return &UsersService{
		repo:         repo,
		logger:       logger,
		jwtSecret:    jwtSecret,
		smtpHost:     smtpHost,
		smtpPort:     smtpPort,
		smtpUsername: smtpUsername,
		smtpPassword: smtpPassword,
	}
}

// Helper method to send email
func (s *UsersService) sendEmail(to, subject, body string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", s.smtpUsername)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/plain", body)

	dialer := gomail.NewDialer(s.smtpHost, s.smtpPort, s.smtpUsername, s.smtpPassword)
	if err := dialer.DialAndSend(msg); err != nil {
		s.logger.Error("Failed to send email to " + to + ": " + err.Error())
		return err
	}
	s.logger.Info("Email sent to " + to)
	return nil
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

	// Send verification code email
	subject := "AY.com - Your Verification Code"
	body := "Hello " + req.Name + ",\n\n" +
		"Thank you for registering with AY.com! Your verification code is:\n\n" +
		verificationCode + "\n\n" +
		"This code is valid for 5 minutes. Please enter it on the registration page to verify your account.\n\n" +
		"Best regards,\nThe AY.com Team"
	if err := s.sendEmail(req.Email, subject, body); err != nil {
		// Log the error but don't fail the registration (user can request a new code)
		s.logger.Error("Failed to send verification email: " + err.Error())
	}

	s.logger.Info("User registered: " + req.Email)
	return &proto.RegisterResponse{UserId: strconv.Itoa(id)}, nil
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

	if verified := user.RegistrationVerified; !verified {
		s.logger.Error("User is not verified, cancelling login: " + req.Email)
		return nil, status.Error(codes.Unauthenticated, "This user's registration is not yet verified!")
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
	return &proto.LoginResponse{AccessToken: accessTokenString, RefreshToken: refreshTokenString}, nil
}

func (s *UsersService) GetUser(ctx context.Context, req *proto.GetUserRequest) (*proto.GetUserResponse, error) {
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

	s.logger.Info("Fetched user: " + user.Email)
	return &proto.GetUserResponse{
		UserId:            strconv.Itoa(user.ID),
		Name:              user.Name,
		Username:          user.Username,
		Email:             user.Email,
		ProfilePictureUrl: user.ProfilePictureURL,
		BannerUrl:         user.BannerURL,
		Bio:               user.Bio,
	}, nil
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

	// Send registration success email
	subject := "AY.com - Registration Successful"
	body := "Hello " + user.Name + ",\n\n" +
		"Congratulations! Your registration with AY.com has been successfully completed.\n\n" +
		"You can now log in to your account and start exploring the platform.\n\n" +
		"Best regards,\nThe AY.com Team"
	if err := s.sendEmail(user.Email, subject, body); err != nil {
		// Log the error but don't fail the verification
		s.logger.Error("Failed to send registration success email: " + err.Error())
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
	// Use the correct field name: RegistrationVerified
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

	// Send the new verification code email
	subject := "AY.com - Your New Verification Code"
	body := "Hello " + user.Name + ",\n\n" +
		"We have generated a new verification code for your AY.com registration:\n\n" +
		verificationCode + "\n\n" +
		"This code is valid for 5 minutes. Please enter it on the registration page to verify your account.\n\n" +
		"Best regards,\nThe AY.com Team"
	if err := s.sendEmail(user.Email, subject, body); err != nil {
		s.logger.Error("Failed to send verification email: " + err.Error())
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

	s.logger.Infof("Security Question: %s", user.SecurityQuestion)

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

// ValidateSecurityAnswer validates the user's security answer against the stored hash.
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

// ResetPassword updates the user's password after successful security answer validation.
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

	// Send a confirmation email
	subject := "AY.com - Password Reset Successful"
	body := "Hello " + user.Name + ",\n\n" +
		"Your password has been successfully reset.\n\n" +
		"If you did not initiate this request, please contact our support team immediately.\n\n" +
		"Best regards,\nThe AY.com Team"
	if err := s.sendEmail(user.Email, subject, body); err != nil {
		s.logger.Errorf("Failed to send password reset confirmation email to %s: %v", user.Email, err)
		// Log the error but don't fail the request
	}

	s.logger.Infof("Password reset successfully for email: %s", req.Email)
	return &proto.ResetPasswordResponse{
		Success: true,
		Message: "Password reset successfully",
	}, nil
}
