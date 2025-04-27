package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UsersClient wraps the gRPC client for the Users microservice
type UsersClient struct {
	client proto.UsersServiceClient
	logger model.Logger // Logger field to hold the passed logger
}

// NewUsersClient creates a new gRPC client for the Users microservice
func NewUsersClient(usersServiceAddr string, logger model.Logger) (*UsersClient, error) {
	// Establish gRPC connection to Users microservice
	conn, err := grpc.Dial(usersServiceAddr, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	client := proto.NewUsersServiceClient(conn)
	return &UsersClient{
		client: client,
		logger: logger,
	}, nil
}

// RegisterHandler handles the /api/register endpoint
func (uc *UsersClient) RegisterHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Log the request using the logger
		uc.logger.Printf("Register request: email=%s", req.Email)

		resp, err := uc.client.RegisterUser(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"userId": resp.UserId,
		})
	}
}

// LoginHandler handles the /api/login endpoint
func (uc *UsersClient) LoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		uc.logger.Printf("Login request: email=%s", req.Email)

		resp, err := uc.client.LoginUser(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.Unauthenticated:
					c.JSON(http.StatusUnauthorized, gin.H{"error": st.Message()})
				case codes.PermissionDenied:
					c.JSON(http.StatusForbidden, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"accessToken":  resp.AccessToken,
			"refreshToken": resp.RefreshToken,
		})
	}
}

// VerifyHandler handles the /api/verify endpoint
func (uc *UsersClient) VerifyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.VerifyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Log the request using the logger
		uc.logger.Printf("Verify request: userId=%s, verificationCode=%s", req.UserId, req.VerificationCode)

		resp, err := uc.client.VerifyUser(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": resp.Success,
			"message": resp.Message,
		})
	}
}

// ResendVerificationCodeHandler handles the /api/resend endpoint
func (uc *UsersClient) ResendVerificationCodeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.ResendRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		uc.logger.Printf("Resend verification code request: userId=%s", req.UserId)

		resp, err := uc.client.ResendVerificationCode(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.NotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": resp.Success,
			"message": resp.Message,
		})
	}
}
