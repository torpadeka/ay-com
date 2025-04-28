package handler

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"github.com/torpadeka/ay-com/api-gateway/storage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UsersClient struct {
	client   proto.UsersServiceClient
	logger   model.Logger
	supabase *storage.SupabaseStorage // New field
}

func NewUsersClient(usersServiceAddr string, logger model.Logger, config model.Config) (*UsersClient, error) {
	conn, err := grpc.Dial(usersServiceAddr, grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Users service: %v", err)
	}

	// Initialize Supabase client
	supabase, err := storage.NewSupabaseStorage(config.SupabaseUrl, config.SupabaseKey, "ay-com")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Supabase storage: %v", err)
	}

	return &UsersClient{
		client:   proto.NewUsersServiceClient(conn),
		logger:   logger,
		supabase: supabase,
	}, nil
}

// @Summary Register a new user
// @Description Registers a new user with profile picture and banner image.
// @Tags Users
// @Accept multipart/form-data
// @Produce json
// @Param name formData string true "User's name"
// @Param username formData string true "User's username"
// @Param email formData string true "User's email"
// @Param password formData string true "User's password"
// @Param gender formData string true "User's gender (male/female)"
// @Param date_of_birth formData string true "User's date of birth (YYYY-MM-DD)"
// @Param security_question formData string true "Security question"
// @Param security_answer formData string true "Security answer"
// @Param profile_picture formData file true "Profile picture"
// @Param banner formData file true "Banner image"
// @Success 200 {object} map[string]int64 "User ID"
// @Failure 400 {object} map[string]string "Bad request - invalid input"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/register [post]
func (uc *UsersClient) RegisterHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse the multipart form (10 MB limit)
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			uc.logger.Errorf("Failed to parse multipart form: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		// Extract form fields
		name := c.Request.FormValue("name")
		username := c.Request.FormValue("username")
		email := c.Request.FormValue("email")
		password := c.Request.FormValue("password")
		gender := c.Request.FormValue("gender")
		dateOfBirth := c.Request.FormValue("date_of_birth")
		securityQuestion := c.Request.FormValue("security_question")
		securityAnswer := c.Request.FormValue("security_answer")
		newsletterSubscribed := c.Request.FormValue("newsletter_subscribed")

		// Validate required fields
		if name == "" || username == "" || email == "" || password == "" || gender == "" || dateOfBirth == "" || securityQuestion == "" || securityAnswer == "" || newsletterSubscribed == "" {
			uc.logger.Error("Missing required fields in registration form")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
			return
		}

		// Extract and validate profile picture
		profilePicture, profileHeader, err := c.Request.FormFile("profile_picture")
		if err != nil {
			uc.logger.Errorf("Failed to get profile picture: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Profile picture is required"})
			return
		}
		defer profilePicture.Close()

		// Validate file type and size
		if !isValidImage(profileHeader) {
			uc.logger.Error("Invalid profile picture format")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Profile picture must be an image (jpg, png, jpeg)"})
			return
		}
		if profileHeader.Size > 5*1024*1024 { // 5MB limit
			uc.logger.Error("Profile picture too large")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Profile picture must be under 5MB"})
			return
		}

		// Extract and validate banner image
		banner, bannerHeader, err := c.Request.FormFile("banner")
		if err != nil {
			uc.logger.Errorf("Failed to get banner image: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Banner image is required"})
			return
		}
		defer banner.Close()

		if !isValidImage(bannerHeader) {
			uc.logger.Error("Invalid banner image format")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Banner image must be an image (jpg, png, jpeg)"})
			return
		}
		if bannerHeader.Size > 5*1024*1024 { // 5MB limit
			uc.logger.Error("Banner image too large")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Banner image must be under 5MB"})
			return
		}

		// Generate a temporary user ID for file naming
		tempUserID := strconv.FormatInt(time.Now().UnixNano(), 10)

		// Upload profile picture to Supabase
		profilePictureURL, err := uc.supabase.UploadFile(c, profilePicture, profileHeader.Filename, tempUserID)
		if err != nil {
			uc.logger.Errorf("Failed to upload profile picture: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile picture"})
			return
		}

		// Upload banner image to Supabase
		bannerURL, err := uc.supabase.UploadFile(c, banner, bannerHeader.Filename, tempUserID)
		if err != nil {
			uc.logger.Errorf("Failed to upload banner image: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner image"})
			return
		}

		var newsletterSubscribedBool bool
		if newsletterSubscribed != "" {
			newsletterSubscribedBool, err = strconv.ParseBool(newsletterSubscribed)
			if err != nil {
				uc.logger.Errorf("Invalid newsletter_subscribed value: %v", err)
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid newsletter_subscribed value, expected true/false"})
				return
			}
		}

		// Create the gRPC request
		req := &proto.RegisterRequest{
			Name:                 name,
			Username:             username,
			Email:                email,
			Password:             password,
			Gender:               gender,
			DateOfBirth:          dateOfBirth,
			SecurityQuestion:     securityQuestion,
			SecurityAnswer:       securityAnswer,
			NewsletterSubscribed: newsletterSubscribedBool,
			ProfilePictureUrl:    profilePictureURL,
			BannerUrl:            bannerURL,
		}

		uc.logger.Infof("Register request: email=%s", email)

		// Call the Users microservice
		resp, err := uc.client.RegisterUser(context.Background(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument:
					c.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
				case codes.AlreadyExists:
					c.JSON(http.StatusConflict, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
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

func isValidImage(header *multipart.FileHeader) bool {
	contentType := header.Header.Get("Content-Type")
	return contentType == "image/jpeg" || contentType == "image/png" || contentType == "image/jpg"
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
