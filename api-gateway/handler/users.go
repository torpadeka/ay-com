package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UsersClient struct {
	client proto.UsersServiceClient
}

func NewUsersClient(addr string) (*UsersClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &UsersClient{client: proto.NewUsersServiceClient(conn)}, nil
}

func (uc *UsersClient) RegisterHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := uc.client.RegisterUser(context.Background(), &req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"userId": resp.UserId, "verificationCode": resp.VerificationCode})
	}
}

func (uc *UsersClient) LoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := uc.client.LoginUser(context.Background(), &req)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"accessToken": resp.AccessToken, "refreshToken": resp.RefreshToken})
	}
}
