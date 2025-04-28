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

// @Summary Register a new user
// @Description Registers a new user with the provided details and sends a verification code to the user's email.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.RegisterRequest true "User registration details"
// @Success 200 {object} map[string]string "Returns the user ID and verification code"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/register [post]
func (uc *UsersClient) RegisterHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Log the request using the logger
		uc.logger.Infof("Register request: email=%s", req.Email)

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

// @Summary Login a user
// @Description Authenticates a user with email and password, returning access and refresh tokens.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.LoginRequest true "User login credentials"
// @Success 200 {object} map[string]string "Returns access and refresh tokens"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 401 {object} map[string]string "Unauthorized - invalid credentials"
// @Failure 403 {object} map[string]string "Forbidden - user is banned"
// @Failure 404 {object} map[string]string "Not found - user does not exist"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/login [post]
func (uc *UsersClient) LoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		uc.logger.Infof("Login request: email=%s", req.Email)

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

// @Summary Verify user registration
// @Description Verifies a user's registration using the provided user ID and verification code.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.VerifyRequest true "User verification details"
// @Success 200 {object} map[string]interface{} "Verification result"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/verify [post]
func (uc *UsersClient) VerifyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.VerifyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Log the request using the logger
		uc.logger.Infof("Verify request: userId=%s, verificationCode=%s", req.UserId, req.VerificationCode)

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

// @Summary Resend verification code
// @Description Resends a verification code to the user's email for the given user ID.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.ResendRequest true "User ID to resend verification code"
// @Success 200 {object} map[string]interface{} "Resend result"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 404 {object} map[string]string "Not found - user does not exist"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/resend [post]
func (uc *UsersClient) ResendVerificationCodeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.ResendRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		uc.logger.Infof("Resend verification code request: userId=%s", req.UserId)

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

// @Summary Check email and username availability
// @Description Checks if the provided email and/or username are available for registration.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.CheckAvailabilityRequest true "Email and/or username to check"
// @Success 200 {object} proto.CheckAvailabilityResponse "Availability result"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/check-availability [post]
func (uc *UsersClient) CheckAvailabilityHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.CheckAvailabilityRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			uc.logger.Errorf("Failed to bind JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Email == "" && req.Username == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "At least one of email or username must be provided"})
			return
		}

		uc.logger.Debugf("Checking availability: email=%s, username=%s", req.Email, req.Username)

		resp, err := uc.client.CheckAvailability(context.Background(), &req)
		if err != nil {
			uc.logger.Errorf("Failed to check availability: %v", err)
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"email_available":    resp.EmailAvailable,
			"username_available": resp.UsernameAvailable,
		})
	}
}

// @Summary Get security question by email
// @Description Retrieves the security question for a user by their email for password reset.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.GetSecurityQuestionRequest true "Email to retrieve security question"
// @Success 200 {object} proto.GetSecurityQuestionResponse "Security question result"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/forgot-password/security-question [post]
func (uc *UsersClient) GetSecurityQuestionHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.GetSecurityQuestionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			uc.logger.Errorf("Failed to bind JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		uc.logger.Infof("GetSecurityQuestion request: email=%s", req.Email)

		resp, err := uc.client.GetSecurityQuestion(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				case codes.FailedPrecondition:
					c.JSON(http.StatusPreconditionFailed, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":           resp.Success,
			"security_question": resp.SecurityQuestion,
			"message":           resp.Message,
		})
	}
}

// @Summary Validate security answer
// @Description Validates the user's security answer for password reset.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.ValidateSecurityAnswerRequest true "Email and security answer"
// @Success 200 {object} proto.ValidateSecurityAnswerResponse "Validation result"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/forgot-password/validate-answer [post]
func (uc *UsersClient) ValidateSecurityAnswerHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.ValidateSecurityAnswerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			uc.logger.Errorf("Failed to bind JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		uc.logger.Infof("ValidateSecurityAnswer request: email=%s", req.Email)

		resp, err := uc.client.ValidateSecurityAnswer(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				case codes.FailedPrecondition:
					c.JSON(http.StatusPreconditionFailed, gin.H{"error": st.Message()})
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

// @Summary Reset user password
// @Description Resets the user's password after validating the security answer.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.ResetPasswordRequest true "Email and new password"
// @Success 200 {object} proto.ResetPasswordResponse "Reset result"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/forgot-password/reset [post]
func (uc *UsersClient) ResetPasswordHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.ResetPasswordRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			uc.logger.Errorf("Failed to bind JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		uc.logger.Infof("ResetPassword request: email=%s", req.Email)

		resp, err := uc.client.ResetPassword(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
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
