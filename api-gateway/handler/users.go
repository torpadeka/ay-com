package handler

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"github.com/torpadeka/ay-com/api-gateway/storage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type UsersClient struct {
	client   proto.UsersServiceClient
	logger   model.Logger
	supabase *storage.SupabaseStorage
}

func NewUsersClient(usersServiceAddr string, logger model.Logger, config model.Config) (*UsersClient, error) {
	conn, err := grpc.NewClient(usersServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Users service: %v", err)
	}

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
// @Description Registers a new user with the provided details, including profile picture and banner image, and initiates email verification.
// @Tags Users
// @Accept multipart/form-data
// @Produce json
// @Param name formData string true "User's full name"
// @Param username formData string true "User's unique username"
// @Param email formData string true "User's email address"
// @Param password formData string true "User's password"
// @Param gender formData string true "User's gender (e.g., male, female)"
// @Param date_of_birth formData string true "User's date of birth in YYYY-MM-DD format"
// @Param security_question formData string true "Security question for password recovery"
// @Param security_answer formData string true "Answer to the security question"
// @Param newsletter_subscribed formData string true "Whether the user subscribes to the newsletter (true/false)"
// @Param profile_picture formData file true "Profile picture image (jpg, png, jpeg, max 5MB)"
// @Param banner formData file true "Banner image (jpg, png, jpeg, max 5MB)"
// @Success 200 {object} map[string]string "Returns the user ID and access token"
// @Failure 400 {object} model.ErrorResponse "Bad request - missing or invalid fields"
// @Failure 409 {object} model.ErrorResponse "Conflict - email or username already exists"
// @Failure 500 {object} model.ErrorResponse "Internal server error - failed to process registration"
// @Router /api/register [post]
func (uc *UsersClient) RegisterHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			uc.logger.Errorf("Failed to parse multipart form: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		name := c.Request.FormValue("name")
		username := c.Request.FormValue("username")
		email := c.Request.FormValue("email")
		password := c.Request.FormValue("password")
		gender := c.Request.FormValue("gender")
		dateOfBirth := c.Request.FormValue("date_of_birth")
		securityQuestion := c.Request.FormValue("security_question")
		securityAnswer := c.Request.FormValue("security_answer")
		newsletterSubscribed := c.Request.FormValue("newsletter_subscribed")

		if name == "" || username == "" || email == "" || password == "" || gender == "" || dateOfBirth == "" || securityQuestion == "" || securityAnswer == "" || newsletterSubscribed == "" {
			uc.logger.Error("Missing required fields in registration form")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
			return
		}

		profilePicture, profileHeader, err := c.Request.FormFile("profile_picture")
		if err != nil {
			uc.logger.Errorf("Failed to get profile picture: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Profile picture is required"})
			return
		}
		defer profilePicture.Close()

		if !isValidImage(profileHeader) {
			uc.logger.Error("Invalid profile picture format")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Profile picture must be an image (jpg, png, jpeg)"})
			return
		}
		if profileHeader.Size > 5*1024*1024 {
			uc.logger.Error("Profile picture too large")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Profile picture must be under 5MB"})
			return
		}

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
		if bannerHeader.Size > 5*1024*1024 {
			uc.logger.Error("Banner image too large")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Banner image must be under 5MB"})
			return
		}

		profilePictureURL, err := uc.supabase.UploadFile(c, profilePicture, profileHeader.Filename, email)
		if err != nil {
			uc.logger.Errorf("Failed to upload profile picture: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile picture"})
			return
		}

		bannerURL, err := uc.supabase.UploadFile(c, banner, bannerHeader.Filename, email)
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
			"userId":      resp.UserId,
			"accessToken": resp.AccessToken,
		})
	}
}

func isValidImage(header *multipart.FileHeader) bool {
	contentType := header.Header.Get("Content-Type")
	return contentType == "image/jpeg" || contentType == "image/png" || contentType == "image/jpg"
}

// @Summary Login a user
// @Description Authenticates a user with email and password, returning an access token, refresh token, and verification status.
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body proto.LoginRequest true "User login credentials (email and password)"
// @Success 200 {object} object{accessToken=string,refreshToken=string,isVerified=bool} "Returns access token, refresh token, and verification status"
// @Failure 400 {object} model.ErrorResponse "Bad request - invalid input"
// @Failure 401 {object} model.ErrorResponse "Unauthorized - invalid credentials"
// @Failure 404 {object} model.ErrorResponse "Not found - user does not exist"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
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
			"isVerified":   resp.IsVerified,
		})
	}
}

// @Summary Verify user registration
// @Description Verifies a user's registration using the provided user ID and verification code sent to their email.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.VerifyRequest true "User verification details (userId and verificationCode)"
// @Success 200 {object} object{success=bool,message=string} "Verification result"
// @Failure 400 {object} model.ErrorResponse "Bad request - invalid input"
// @Failure 500 {object} model.ErrorResponse "Internal server error - failed to verify user"
// @Router /api/verify [post]
func (uc *UsersClient) VerifyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.VerifyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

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
// @Description Resends a new verification code to the user's email for the given user ID if the user is not yet verified.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.ResendRequest true "User ID to resend verification code (userId)"
// @Success 200 {object} object{success=bool,message=string} "Resend result"
// @Failure 400 {object} model.ErrorResponse "Bad request - invalid user ID"
// @Failure 404 {object} model.ErrorResponse "Not found - user does not exist"
// @Failure 500 {object} model.ErrorResponse "Internal server error - failed to resend verification code"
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
// @Param request body proto.CheckAvailabilityRequest true "Email and/or username to check (email and/or username)"
// @Success 200 {object} object{email_available=string,username_available=string} "Availability result"
// @Failure 400 {object} model.ErrorResponse "Bad request - invalid input or neither email nor username provided"
// @Failure 500 {object} model.ErrorResponse "Internal server error - failed to check availability"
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
// @Description Retrieves the security question for a user by their email for password reset purposes.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.GetSecurityQuestionRequest true "Email to retrieve security question (email)"
// @Success 200 {object} object{success=bool,security_question=string,message=string} "Security question result"
// @Failure 400 {object} model.ErrorResponse "Bad request - invalid input"
// @Failure 412 {object} model.ErrorResponse "Precondition failed - security question not set"
// @Failure 500 {object} model.ErrorResponse "Internal server error - failed to retrieve security question"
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
// @Description Validates the user's security answer for password reset, ensuring it matches the stored answer.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.ValidateSecurityAnswerRequest true "Email and security answer to validate (email and answer)"
// @Success 200 {object} object{success=bool,message=string} "Validation result"
// @Failure 400 {object} model.ErrorResponse "Bad request - invalid input"
// @Failure 412 {object} model.ErrorResponse "Precondition failed - security answer not set"
// @Failure 500 {object} model.ErrorResponse "Internal server error - failed to validate security answer"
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
// @Description Resets the user's password after successful security answer validation.
// @Tags Users
// @Accept json
// @Produce json
// @Param request body proto.ResetPasswordRequest true "Email and new password to reset (email and newPassword)"
// @Success 200 {object} object{success=bool,message=string} "Reset result"
// @Failure 400 {object} model.ErrorResponse "Bad request - invalid input or new password matches old password"
// @Failure 500 {object} model.ErrorResponse "Internal server error - failed to reset password"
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

// @Summary Get user details by token
// @Description Retrieves the details of the authenticated user using the provided JWT token.
// @Tags Users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} object{userId=string,name=string,username=string,email=string,profilePictureUrl=string,bannerUrl=string,bio=string,registrationVerified=bool} "Returns the user's details"
// @Failure 401 {object} model.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} model.ErrorResponse "Internal server error - failed to retrieve user details"
// @Router /api/user/token [get]
func (uc *UsersClient) GetUserHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing or invalid Authorization header"})
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		req := &proto.GetUserByTokenRequest{
			Token: token,
		}

		uc.logger.Infof("GetUserByToken request: token=%s", token)

		resp, err := uc.client.GetUserByToken(context.Background(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.Unauthenticated:
					c.JSON(http.StatusUnauthorized, gin.H{"error": st.Message()})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"userId":               resp.UserId,
			"name":                 resp.Name,
			"username":             resp.Username,
			"email":                resp.Email,
			"profilePictureUrl":    resp.ProfilePictureUrl,
			"bannerUrl":            resp.BannerUrl,
			"bio":                  resp.Bio,
			"isBanned":             resp.IsBanned,
			"isPremium":            resp.IsPremium,
			"isPrivate":            resp.IsPrivate,
			"isVerified":           resp.IsVerified,
			"registrationVerified": resp.RegistrationVerified,
		})
	}
}
