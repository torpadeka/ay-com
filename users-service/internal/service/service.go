package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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
)

type UserService struct {
	proto.UnimplementedUsersServiceServer
	repo      *repository.UserRepository
	logger    *logger.Logger
	jwtSecret string
}

func NewUserService(repo *repository.UserRepository, logger *logger.Logger, jwtSecret string) *UserService {
	return &UserService{repo: repo, logger: logger, jwtSecret: jwtSecret}
}

func (s *UserService) RegisterUser(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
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
		Name:                   req.Name,
		Username:               req.Username,
		Email:                  req.Email,
		PasswordHash:           string(passwordHash),
		Gender:                 req.Gender,
		DateOfBirth:            dob,
		SecurityQuestion:       req.SecurityQuestion,
		SecurityAnswerHash:     req.SecurityAnswer, // Should be hashed in production
		VerificationCode:       verificationCode,
		VerificationCodeExpiry: time.Now().Add(5 * time.Minute),
	}

	id, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		s.logger.Error("Failed to create user: " + err.Error())
		return nil, status.Error(codes.Internal, "Failed to create user")
	}

	s.logger.Info("User registered: " + req.Email)
	return &proto.RegisterResponse{UserId: strconv.Itoa(id), VerificationCode: verificationCode}, nil
}

func (s *UserService) LoginUser(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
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
	return &proto.LoginResponse{AccessToken: accessTokenString, RefreshToken: refreshTokenString}, nil
}

func (s *UserService) GetUser(ctx context.Context, req *proto.GetUserRequest) (*proto.GetUserResponse, error) {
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
