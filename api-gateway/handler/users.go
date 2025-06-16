package handler

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/torpadeka/ay-com/api-gateway/model"
	"github.com/torpadeka/ay-com/api-gateway/proto"
	"github.com/torpadeka/ay-com/api-gateway/storage"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/people/v1"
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

var googleOauthConfig *oauth2.Config

func (uc *UsersClient) SetupGoogleOauth(config model.Config) {
	googleOauthConfig = &oauth2.Config{
		ClientID:     config.GoogleClientID,
		ClientSecret: config.GoogleClientSecret,
		RedirectURL:  config.GoogleRedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}
}

// @Summary      Initiate Google OAuth2 login
// @Description  Redirects the user to Google's OAuth2 consent screen for authentication.
// @Tags         Auth
// @Produce      json
// @Success      302  {string}  string  "Redirects to Google login page"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /auth/google/login [get]
func (uc *UsersClient) GoogleLoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Generate a random state for CSRF protection
		state := generateStateOauthCookie(c)
		url := googleOauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
		c.Redirect(http.StatusFound, url)
	}
}

// @Summary      Google OAuth2 callback
// @Description  Handles the callback from Google after user authentication, exchanges the authorization code for a token, retrieves user info, and logs the user in by setting authentication cookies.
// @Tags         Auth
// @Produce      json
// @Param        code   query  string  true  "Authorization code from Google"
// @Param        state  query  string  true  "State parameter for CSRF protection"
// @Success      302  {string}  string  "Redirects to frontend login page"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid OAuth state"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error - failed to process Google login"
// @Router       /auth/google/callback [get]
func (uc *UsersClient) GoogleCallbackHandler(config model.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		state := c.Query("state")
		cookieState, _ := c.Cookie("oauthstate")
		if state != cookieState {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid OAuth state"})
			return
		}

		code := c.Query("code")
		token, err := googleOauthConfig.Exchange(context.Background(), code)
		if err != nil {
			uc.logger.Errorf("Failed to exchange token: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange token"})
			return
		}

		client := googleOauthConfig.Client(context.Background(), token)
		peopleService, err := people.NewService(context.Background(), option.WithHTTPClient(client))
		if err != nil {
			uc.logger.Errorf("Failed to create people service: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create people service"})
			return
		}

		person, err := peopleService.People.Get("people/me").PersonFields("names,emailAddresses,photos,genders,birthdays").Do()
		if err != nil {
			uc.logger.Errorf("Failed to get user info: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user info"})
			return
		}

		var email, name, profilePicture, gender, dateOfBirth string
		if len(person.EmailAddresses) > 0 {
			email = person.EmailAddresses[0].Value
		}
		if len(person.Names) > 0 {
			name = person.Names[0].DisplayName
		}
		if len(person.Photos) > 0 {
			profilePicture = person.Photos[0].Url
			profilePicture = strings.Replace(profilePicture, "=s100", "=s400", 1)
		}
		if len(person.Genders) > 0 {
			gender = person.Genders[0].Value
		}
		if len(person.Birthdays) > 0 {
			dateOfBirth = person.Birthdays[0].Text
		}
		googleID := strings.TrimPrefix(person.ResourceName, "people/")

		// Warm up google's servers so the profile picture doesn't just give up loading
		if profilePicture != "" {
			go func(url string) {
				resp, err := http.Get(url)
				if err != nil {
					uc.logger.Errorf("Failed to pre-warm profile picture: %v", err)
					return
				}
				defer resp.Body.Close()
				uc.logger.Infof("Pre-warmed profile picture: %s", url)
			}(profilePicture)
		}

		req := &proto.GoogleLoginRequest{
			GoogleId:          googleID,
			Email:             email,
			Name:              name,
			AccessToken:       token.AccessToken,
			ProfilePictureUrl: profilePicture,
			Gender:            gender,
			DateOfBirth:       dateOfBirth,
		}

		resp, err := uc.client.GoogleLogin(context.Background(), req)
		if err != nil {
			uc.logger.Errorf("Failed to process Google login: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process Google login"})
			return
		}

		// Set access token in an HTTP-only, secure cookie
		c.SetCookie("access_token", resp.AccessToken, 3600, "/", "localhost", false, true)
		c.SetCookie("refresh_token", resp.RefreshToken, 3600, "/", "localhost", false, true)
		c.SetCookie("is_verified", "true", 3600, "/", "localhost", false, true)
		c.SetCookie("user_id", resp.UserId, 3600, "/", "localhost", false, true)

		// Redirect to frontend without sensitive data in the URL
		redirectUrl := config.FrontendURL + "/login"
		c.Redirect(http.StatusFound, redirectUrl)
	}
}

func generateStateOauthCookie(c *gin.Context) string {
	b := make([]byte, 16)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)
	c.SetCookie("oauthstate", state, 3600, "/", "", false, true)
	return state
}

// @Summary      Refresh access token
// @Description  Refreshes the access token using the refresh token stored in an HTTP-only cookie. The client must include credentials (e.g., `withCredentials: true` in Axios) to send cookies.
// @Tags         Authentication
// @Produce      json
// @Success      200  {object}  object{message=string}  "Returns a success message; new access token is set in cookie"
// @Success      200  {example}  {"message": "Token refreshed successfully"}
// @Failure      401  {object}  model.ErrorResponse  "Unauthorized - refresh token missing or invalid"
// @Failure      401  {example}  {"error": "Invalid refresh token"}
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/refresh-token [post]
func (uc *UsersClient) RefreshTokenHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		refreshToken, err := c.Cookie("refresh_token")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No refresh token found"})
			return
		}

		req := &proto.RefreshTokenRequest{
			RefreshToken: refreshToken,
		}

		resp, err := uc.client.RefreshToken(context.Background(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.Unauthenticated:
					c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		// Set new access token in cookie
		c.SetCookie("access_token", resp.AccessToken, 3600, "/", "localhost", false, true)
		c.SetCookie("refresh_token", resp.RefreshToken, 3600, "/", "localhost", false, true)
		c.JSON(http.StatusOK, gin.H{"message": "Token refreshed successfully"})
	}
}

// @Summary      Retrieve and validate session data
// @Description  Fetches the access token, refresh token, user ID, and verification status from HTTP-only cookies, and validates the session with the users-service. The client must include credentials (e.g., `withCredentials: true` in Axios) to send cookies.
// @Tags         Authentication
// @Produce      json
// @Success      200  {object}  object{accessToken=string,refreshToken=string,userId=string,isVerified=bool,dataComplete=bool}  "Session data"
// @Success      200  {example}  {"accessToken": "jwt.token.here", "refreshToken": "refresh.token.here", "userId": "123", "isVerified": true, "dataComplete": true}
// @Failure      401  {object}  model.ErrorResponse  "Unauthorized - cookies missing or session invalid"
// @Failure      401  {example}  {"error": "Invalid session"}
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/session [get]
func (uc *UsersClient) GetSessionHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, err := c.Cookie("access_token")
		uc.logger.Debug(accessToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No session found"})
			return
		}
		refreshToken, err := c.Cookie("refresh_token")
		uc.logger.Debug(refreshToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No session found"})
			return
		}
		userId, err := c.Cookie("user_id")
		uc.logger.Debug(userId)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No session found"})
			return
		}
		isVerifiedStr, err := c.Cookie("is_verified")
		uc.logger.Debug(isVerifiedStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No session found"})
			return
		}
		isVerified, err := strconv.ParseBool(isVerifiedStr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid is_verified value"})
			return
		}

		// Validate the session with the users-service
		req := &proto.VerifySessionRequest{
			UserId:      userId,
			AccessToken: accessToken,
		}
		resp, err := uc.client.VerifySession(context.Background(), req)

		uc.logger.Debug(resp.String())
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.Unauthenticated:
					c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		if !resp.IsValid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"accessToken":  accessToken,
			"refreshToken": refreshToken,
			"userId":       userId,
			"isVerified":   isVerified,
			"dataComplete": resp.DataComplete,
		})
	}
}

// @Summary 			Register a new user
// @Description 	Registers a new user with the provided details, including profile picture and banner image, and initiates email verification. Sets access_token, refresh_token, user_id, is_verified, and data_complete as HTTP-only cookies.
// @Tags 					Users
// @Accept 				multipart/form-data
// @Produce 			json
// @Param 				name 									formData 	string 	true 	"User's full name"
// @Param 				username 							formData 	string 	true 	"User's unique username"
// @Param 				email 								formData 	string 	true 	"User's email address"
// @Param 				password 							formData 	string 	true 	"User's password"
// @Param 				gender 								formData 	string 	true 	"User's gender (e.g., male, female)"
// @Param 				date_of_birth 				formData 	string 	true 	"User's date of birth in YYYY-MM-DD format"
// @Param 				security_question 		formData 	string 	true 	"Security question for password recovery"
// @Param 				security_answer 			formData 	string 	true 	"Answer to the security question"
// @Param 				newsletter_subscribed formData 	string 	true 	"Whether the user subscribes to the newsletter (true/false)"
// @Param 				profile_picture 			formData 	file 	true 	"Profile picture image (jpg, png, jpeg, max 5MB)"
// @Param 				banner 								formData 	file 	true 	"Banner image (jpg, png, jpeg, max 5MB)"
// @Success 			200 	{object} 	object{message=string} 	"Registration successful, verification email sent"
// @Success 			200 	{example} 	{"message": "Registration successful, verification email sent"}
// @Failure 			400 	{object} 	model.ErrorResponse "Bad request - missing or invalid fields"
// @Failure 			409 	{object} 	model.ErrorResponse "Conflict - email or username already exists"
// @Failure 			500 	{object} 	model.ErrorResponse "Internal server error"
// @Router 				/api/register [post]
func (uc *UsersClient) RegisterHandler(config model.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil { // 10MB max memory for multipart form
			uc.logger.Errorf("Failed to parse multipart form: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		name := c.Request.FormValue("name")
		username := c.Request.FormValue("username")
		email := c.Request.FormValue("email")
		password := c.Request.FormValue("password")
		// confirmPassword := c.Request.FormValue("confirm_password") // Handled by frontend [cite: 69]
		gender := c.Request.FormValue("gender")
		dateOfBirth := c.Request.FormValue("date_of_birth") // Expected format: YYYY-MM-DD
		securityQuestion := c.Request.FormValue("security_question")
		securityAnswer := c.Request.FormValue("security_answer")
		newsletterSubscribedStr := c.Request.FormValue("newsletter_subscribed")

		// --- Form Value Validations ---
		var validationErrors []string
		if name == "" || username == "" || email == "" || password == "" || gender == "" || dateOfBirth == "" || securityQuestion == "" || securityAnswer == "" || newsletterSubscribedStr == "" {
			validationErrors = append(validationErrors, "Missing required fields.") // General message, specific below
		}

		if !isValidName(name) { // [cite: 64]
			validationErrors = append(validationErrors, "Name must be more than 4 characters and contain no symbols or numbers.")
		}
		// Username uniqueness is typically checked by the microservice/database [cite: 65]
		// Basic username format validation can be added if needed (e.g., length, allowed characters)
		if !isValidEmail(email) { // [cite: 66]
			validationErrors = append(validationErrors, "Invalid email format. Expected format: example@domain.com.")
		}
		// Email uniqueness is typically checked by the microservice/database [cite: 67]

		validPass, passErrors := isValidPassword(password) // [cite: 68]
		if !validPass {
			validationErrors = append(validationErrors, passErrors...)
		}
		// Password and confirm password must be the same - this validation is usually done client-side. [cite: 69]
		// The backend receives the final password.

		if !isValidGender(gender) { // [cite: 70]
			validationErrors = append(validationErrors, "Gender must be 'male' or 'female'.")
		}
		validAge, ageErr := isValidAge(dateOfBirth) // [cite: 71]
		if ageErr != nil {
			validationErrors = append(validationErrors, ageErr.Error())
		} else if !validAge {
			validationErrors = append(validationErrors, "User must be at least 13 years old.")
		}

		newsletterSubscribed, err := strconv.ParseBool(newsletterSubscribedStr)
		if err != nil {
			validationErrors = append(validationErrors, "Invalid newsletter_subscribed value, expected true or false.")
		}

		if len(validationErrors) > 0 {
			uc.logger.Errorf("Registration validation failed: %v", validationErrors)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": validationErrors})
			return
		}
		// --- End Form Value Validations ---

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
		if profileHeader.Size > 5*1024*1024 { // 5MB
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
		if bannerHeader.Size > 5*1024*1024 { // 5MB
			uc.logger.Error("Banner image too large")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Banner image must be under 5MB"})
			return
		}

		profilePictureURL, err := uc.supabase.UploadUserFile(c, profilePicture, profileHeader.Filename, email)
		if err != nil {
			uc.logger.Errorf("Failed to upload profile picture: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile picture"})
			return
		}

		bannerURL, err := uc.supabase.UploadUserFile(c, banner, bannerHeader.Filename, email)
		if err != nil {
			uc.logger.Errorf("Failed to upload banner image: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner image"})
			return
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
			NewsletterSubscribed: newsletterSubscribed,
			ProfilePictureUrl:    profilePictureURL,
			BannerUrl:            bannerURL,
		}

		uc.logger.Infof("Register request to microservice: email=%s", email)

		resp, err := uc.client.RegisterUser(context.Background(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument: // This could be from microservice-side validation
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

		// Set cookies upon successful registration by the microservice
		c.SetCookie("access_token", resp.AccessToken, 3600, "/", "localhost", false, true)
		c.SetCookie("refresh_token", resp.RefreshToken, 3600, "/", "localhost", false, true)
		c.SetCookie("user_id", resp.UserId, 3600, "/", "localhost", false, true)
		// is_verified is false because email verification is pending. [cite: 80]
		c.SetCookie("is_verified", strconv.FormatBool(resp.IsVerified), 3600, "/", "localhost", false, false) // resp.IsVerified should be false initially
		c.SetCookie("data_complete", "true", 3600, "/", "localhost", false, false)                            // All data provided for standard registration

		// Frontend should redirect to Login Page after successful registration and email sent [cite: 80]
		// Or, show a message "Please verify your email" and then redirect or provide a link to login.
		// The redirect to FrontendURL is generic; frontend should handle the next step.
		c.JSON(http.StatusOK, gin.H{"message": "Registration successful. Please check your email to verify your account.", "userId": resp.UserId})
		// No automatic redirect here, frontend can decide based on the response.
		// c.Redirect(http.StatusFound, config.FrontendURL + "/login") // Example if direct redirect is desired
	}
}

func isValidName(name string) bool {
	if len(name) <= 4 { // Must be more than 4 characters [cite: 64]
		return false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsSpace(r) { // and there must be no symbols or numbers [cite: 64] (allowing spaces in names)
			return false
		}
	}
	return true
}

func isValidEmail(email string) bool {
	// Validate the email to match the following pattern [email name]@[domain].com [cite: 66]
	// A more robust regex is generally used for email validation.
	// This regex is a simplified version based on the document's description.
	// Consider using a library for more comprehensive email validation if needed.
	regex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.com$`)
	return regex.MatchString(email)
}

func isValidPassword(password string) (bool, []string) {
	var errors []string
	if len(password) < 8 {
		errors = append(errors, "Password must be at least 8 characters long.")
	}
	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	if !hasUpper {
		errors = append(errors, "Password must contain at least one uppercase letter.")
	}
	if !hasLower {
		errors = append(errors, "Password must contain at least one lowercase letter.")
	}
	if !hasNumber {
		errors = append(errors, "Password must contain at least one number.")
	}
	if !hasSpecial {
		errors = append(errors, "Password must contain at least one special character.")
	}
	// Document requires at least 4 different validations in the password field. [cite: 68]
	// The above checks (length, uppercase, lowercase, number, special char) satisfy this if at least 4 fail or pass.
	// The requirement is a bit ambiguous, but this covers common strong password policies.
	return len(errors) == 0, errors
}

func isValidGender(gender string) bool {
	g := strings.ToLower(gender)
	return g == "male" || g == "female" // Validate the gender must be male or female. [cite: 70]
}

func isValidAge(dateOfBirth string) (bool, error) {
	// Validate the age must be greater than or equal to 13 years old. [cite: 71]
	// Assuming dateOfBirth is in "YYYY-MM-DD" format
	dob, err := time.Parse("2006-01-02", dateOfBirth)
	if err != nil {
		return false, fmt.Errorf("invalid date of birth format, expected YYYY-MM-DD: %v", err)
	}
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	return age >= 13, nil
}

func isValidImage(header *multipart.FileHeader) bool {
	contentType := header.Header.Get("Content-Type")
	return contentType == "image/jpeg" || contentType == "image/png" || contentType == "image/jpg"
}

type VerifyRecaptchaResponse struct {
	Success     bool     `json:"success"`
	ChallengeTS string   `json:"challenge_ts"`
	Hostname    string   `json:"hostname"`
	ErrorCodes  []string `json:"error-codes"`
}

func (uc *UsersClient) VerifyRecaptcha(secretKey, token string) bool {
	resp, err := http.PostForm("https://www.google.com/recaptcha/api/siteverify", url.Values{
		"secret":   {secretKey},
		"response": {token},
	})
	if err != nil {
		uc.logger.Errorf("failed to send request to reCAPTCHA siteverify: %v", err)
		return false
	}
	defer resp.Body.Close()

	var result VerifyRecaptchaResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		uc.logger.Errorf("failed to decode reCAPTCHA response: %v", err)
		return false
	}

	if !result.Success {
		uc.logger.Errorf("reCAPTCHA verification failed: error-codes=%v", result.ErrorCodes)
		return false
	}
	return true
}

// @Summary      Login a user
// @Description  Authenticates a user with email, password, and reCAPTCHA token. Sets access_token, refresh_token, user_id, is_verified, and data_complete as HTTP-only cookies.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request  body  proto.LoginRequest  true  "User login credentials (email, password, and reCAPTCHA token)"
// @Success      200  {object}  object{message=string}  "Login successful"
// @Success      200  {example}  {"message": "Login successful"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input or missing reCAPTCHA token"
// @Failure      401  {object}  model.ErrorResponse  "Unauthorized - invalid credentials or reCAPTCHA token"
// @Failure      403  {object}  model.ErrorResponse  "Forbidden - user not verified"
// @Failure      404  {object}  model.ErrorResponse  "Not found - user does not exist"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/login [post]
func (uc *UsersClient) LoginHandler(config model.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		uc.logger.Infof("Login request: email=%s", req.Email)

		// Validate reCAPTCHA token
		recaptchaSecretKey := config.CaptchaSecretKey
		if req.RecaptchaToken == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "reCAPTCHA token is required"})
			return
		}

		isValid := uc.VerifyRecaptcha(recaptchaSecretKey, req.RecaptchaToken)
		if !isValid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid reCAPTCHA token"})
			return
		}

		// Proceed with user authentication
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

		// Set cookies
		c.SetCookie("access_token", resp.AccessToken, 3600, "/", "localhost", false, true)
		c.SetCookie("refresh_token", resp.RefreshToken, 3600, "/", "localhost", false, true)
		c.SetCookie("is_verified", strconv.FormatBool(resp.IsVerified), 3600, "/", "localhost", false, true)
		c.SetCookie("user_id", resp.UserId, 3600, "/", "localhost", false, true)
		c.SetCookie("data_complete", strconv.FormatBool(resp.DataComplete), 3600, "/", "localhost", false, true)

		c.JSON(http.StatusOK, gin.H{"message": "Login successful"})
		c.Redirect(http.StatusFound, config.FrontendURL)
	}
}

func (uc *UsersClient) LogoutHandler(config model.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the token from the Authorization header or cookie
		tokenStr := c.GetHeader("Authorization")
		if tokenStr == "" {
			tokenStr = c.Request.Header.Get("X-Token") // Fallback if using a custom header
			if tokenStr == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "No token provided"})
				return
			}
		}

		// Should implement token invalidation on the microservice, but im lazy

		// Clear cookies on the response
		c.SetCookie("access_token", "", -1, "/", "", false, true)
		c.SetCookie("refresh_token", "", -1, "/", "", false, true)

		c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
	}
}

// @Summary      Verify user registration
// @Description  Verifies a user's registration using the provided user ID and verification code sent to their email. Updates the is_verified cookie on success.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request  body  proto.VerifyRequest  true  "User verification details (userId and verificationCode)"
// @Success      200  {object}  object{success=bool,message=string}  "Verification result"
// @Success      200  {example}  {"success": true, "message": "User verified successfully"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/verify [post]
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

		c.SetCookie("is_verified", "true", 3600, "/", "localhost", false, true)

		c.JSON(http.StatusOK, gin.H{
			"success": resp.Success,
			"message": resp.Message,
		})
	}
}

// @Summary      Resend verification code
// @Description  Resends a new verification code to the user's email for the given user ID if the user is not yet verified.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request  body  proto.ResendRequest  true  "User ID to resend verification code (userId)"
// @Success      200  {object}  object{success=bool,message=string}  "Resend result"
// @Success      200  {example}  {"success": true, "message": "Verification code resent successfully"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid user ID"
// @Failure      404  {object}  model.ErrorResponse  "Not found - user does not exist"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/resend [post]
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

// @Summary      Check email and username availability
// @Description  Checks if the provided email and/or username are available for registration.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request  body  proto.CheckAvailabilityRequest  true  "Email and/or username to check (email and/or username)"
// @Success      200  {object}  object{emailAvailable=bool,usernameAvailable=bool}  "Availability result"
// @Success      200  {example}  {"emailAvailable": true, "usernameAvailable": false}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - neither email nor username provided"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/check-availability [post]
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
			"emailAvailable":    resp.EmailAvailable,
			"usernameAvailable": resp.UsernameAvailable,
		})
	}
}

// @Summary      Get security question by email
// @Description  Retrieves the security question for a user by their email for password reset purposes.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request  body  proto.GetSecurityQuestionRequest  true  "Email to retrieve security question (email)"
// @Success      200  {object}  object{success=bool,securityQuestion=string,message=string}  "Security question result"
// @Success      200  {example}  {"success": true, "securityQuestion": "What is your favorite color?", "message": "Security question retrieved successfully"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      412  {object}  model.ErrorResponse  "Precondition failed - security question not set"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/forgot-password/security-question [post]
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
			"success":          resp.Success,
			"securityQuestion": resp.SecurityQuestion,
			"message":          resp.Message,
		})
	}
}

// @Summary      Validate security answer
// @Description  Validates the user's security answer for password reset, ensuring it matches the stored answer.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request  body  proto.ValidateSecurityAnswerRequest  true  "Email and security answer to validate (email and answer)"
// @Success      200  {object}  object{success=bool,message=string}  "Validation result"
// @Success      200  {example}  {"success": true, "message": "Security answer validated successfully"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      412  {object}  model.ErrorResponse  "Precondition failed - security answer not set"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/forgot-password/validate-answer [post]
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

// @Summary      Reset user password
// @Description  Resets the user's password after successful security answer validation.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        request  body  proto.ResetPasswordRequest  true  "Email and new password to reset (email and newPassword)"
// @Success      200  {object}  object{success=bool,message=string}  "Reset result"
// @Success      200  {example}  {"success": true, "message": "Password reset successfully"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input or new password matches old password"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/forgot-password/reset [post]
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

// @Summary      Get user details by token
// @Description  Retrieves the details of the authenticated user using the provided JWT token in the Authorization header.
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  object{userId=string,name=string,username=string,email=string,profilePictureUrl=string,bannerUrl=string,bio=string,isBanned=bool,isPremium=bool,isPrivate=bool,isVerified=bool,registrationVerified=bool,deactivated=bool}  "User details"
// @Success      200  {example}  {"userId": "123", "name": "John Doe", "username": "johndoe", "email": "john@example.com", "profilePictureUrl": "http://example.com/profile.jpg", "bannerUrl": "http://example.com/banner.jpg", "bio": "Hello!", "isBanned": false, "isPremium": false, "isPrivate": false, "isVerified": true, "registrationVerified": true, "deactivated": false}
// @Failure      401  {object}  model.ErrorResponse  "Unauthorized - invalid or missing token"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/user/token [get]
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
			"deactivated":          resp.Deactivated,
			"isAdmin":              resp.IsAdmin,
		})
	}
}

// @Summary      Complete Google user data
// @Description  Completes the registration data for a user authenticated via Google by providing additional details like password, security question, and banner image. Sets data_complete cookie on success.
// @Tags         Users
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id           formData  string  true  "User ID"
// @Param        email             formData  string  true  "User's email address"
// @Param        password          formData  string  true  "User's password"
// @Param        security_question formData  string  true  "Security question for password recovery"
// @Param        security_answer   formData  string  true  "Answer to the security question"
// @Param        banner            formData  file    true  "Banner image (jpg, png, jpeg, max 5MB)"
// @Success      200  {object}  object{message=string}  "Data completion successful"
// @Success      200  {example}  {"message": "Data Completion successful"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing or invalid fields"
// @Failure      409  {object}  model.ErrorResponse  "Conflict - email already exists"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/complete-google-user-data [post]
func (uc *UsersClient) CompleteGoogleUserDataHandler(config model.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			uc.logger.Errorf("Failed to parse multipart form: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		userId := c.Request.FormValue("user_id")
		email := c.Request.FormValue("email")
		password := c.Request.FormValue("password")
		securityQuestion := c.Request.FormValue("security_question")
		securityAnswer := c.Request.FormValue("security_answer")

		if password == "" || securityQuestion == "" || securityAnswer == "" {
			uc.logger.Error("Missing required fields in data completion form")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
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

		bannerURL, err := uc.supabase.UploadUserFile(c, banner, bannerHeader.Filename, email)
		if err != nil {
			uc.logger.Errorf("Failed to upload banner image: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner image"})
			return
		}

		req := &proto.CompleteGoogleUserDataRequest{
			UserId:           userId,
			Email:            email,
			Password:         password,
			SecurityQuestion: securityQuestion,
			SecurityAnswer:   securityAnswer,
			BannerUrl:        bannerURL,
		}

		uc.logger.Infof("Completing data request: email=%s", email)

		_, err = uc.client.CompleteGoogleUserData(context.Background(), req)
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

		c.SetCookie("data_complete", "true", 3600, "/", "localhost", false, true)

		c.JSON(http.StatusOK, gin.H{"message": "Data Completion successful"})
		c.Redirect(http.StatusFound, config.FrontendURL)
	}
}

// @Summary      Get user details by id
// @Description  Retrieves the details of the authenticated user using the provided JWT token in the Authorization header.
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  object{userId=string,name=string,username=string,email=string,profilePictureUrl=string,bannerUrl=string,bio=string,isBanned=bool,isPremium=bool,isPrivate=bool,isVerified=bool,registrationVerified=bool,deactivated=bool,isAdmin=bool,date_of_birth=string,gender=string}  "User details"
// @Success      200  {example}  {"userId": "123", "name": "John Doe", "username": "johndoe", "email": "john@example.com", "profilePictureUrl": "http://example.com/profile.jpg", "bannerUrl": "http://example.com/banner.jpg", "bio": "Hello!", "isBanned": false, "isPremium": false, "isPrivate": false, "isVerified": true, "registrationVerified": true, "deactivated": false, "isAdmin": false, "date_of_birth": "1990-01-01T00:00:00Z", "gender": "male"}
// @Failure      401  {object}  model.ErrorResponse  "Unauthorized - invalid or missing token"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/user/token [get]
func (uc *UsersClient) GetUserByIdHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.Param("user_id")
		if userId == "" {
			uc.logger.Errorf("Missing user_id in path")
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		uc.logger.Infof("GetUserById request: id=%s", userId)

		var req proto.GetUserByIdRequest
		req.UserId = userId

		resp, err := uc.client.GetUserById(context.Background(), &req)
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
			"deactivated":          resp.Deactivated,
			"isAdmin":              resp.IsAdmin,
			"createdAt":            resp.CreatedAt,
			"date_of_birth":        resp.DateOfBirth, // New field
			"gender":               resp.Gender,      // New field
		})
	}
}

// @Summary      Get followers of a user
// @Description  Retrieves the list of users following the specified user ID.
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        user_id  path  string  true  "User ID"
// @Success      200  {object}  object{followers=[]object{user_id=string,name=string,username=string,profile_picture_url=string}}  "List of followers"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid user ID"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/user/{user_id}/followers [get]
func (uc *UsersClient) GetFollowersHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.Param("user_id")
		if userId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		req := &proto.GetFollowersRequest{UserId: userId}
		resp, err := uc.client.GetFollowers(context.Background(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{"followers": resp.Followers})
	}
}

// @Summary      Get users a user is following
// @Description  Retrieves the list of users the specified user ID is following.
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        user_id  path  string  true  "User ID"
// @Success      200  {object}  object{following=[]object{user_id=string,name=string,username=string,profile_picture_url=string}}  "List of following"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid user ID"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/user/{user_id}/following [get]
func (uc *UsersClient) GetFollowingHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.Param("user_id")
		if userId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		req := &proto.GetFollowingRequest{UserId: userId}
		resp, err := uc.client.GetFollowing(context.Background(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{"following": resp.Following})
	}
}

// @Summary      Follow a user
// @Description  Allows the authenticated user to follow another user.
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body  proto.FollowUserRequest  true  "Follower and following user IDs"
// @Success      200  {object}  object{success=bool,message=string}  "Follow result"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/follow [post]
func (uc *UsersClient) FollowUserHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.FollowUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		resp, err := uc.client.FollowUser(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": resp.Success, "message": resp.Message})
	}
}

// @Summary      Unfollow a user
// @Description  Allows the authenticated user to unfollow another user.
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body  proto.UnfollowUserRequest  true  "Follower and following user IDs"
// @Success      200  {object}  object{success=bool,message=string}  "Unfollow result"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/unfollow [post]
func (uc *UsersClient) UnfollowUserHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.UnfollowUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		resp, err := uc.client.UnfollowUser(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": resp.Success, "message": resp.Message})
	}
}

// @Summary      Check follow status
// @Description  Checks if the authenticated user is following another user.
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body  proto.CheckFollowStatusRequest  true  "Follower and following user IDs"
// @Success      200  {object}  object{is_following=bool,message=string}  "Follow status"
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid input"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/check-follow [post]
func (uc *UsersClient) CheckFollowStatusHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req proto.CheckFollowStatusRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		resp, err := uc.client.CheckFollowStatus(context.Background(), &req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{"is_following": resp.IsFollowing, "message": resp.Message})
	}
}

// @Summary      Get user details by username
// @Description  Retrieves the details of a user using their username.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        username  path  string  true  "Username of the user"
// @Success      200  {object}  object{userId=string,name=string,username=string,email=string,profilePictureUrl=string,bannerUrl=string,bio=string,isBanned=bool,isPremium=bool,isPrivate=bool,isVerified=bool,registrationVerified=bool,deactivated=bool,createdAt=string}  "User details"
// @Success      200  {example}  {"userId": "123", "name": "John Doe", "username": "johndoe", "email": "john@example.com", "profilePictureUrl": "http://example.com/profile.jpg", "bannerUrl": "http://example.com/banner.jpg", "bio": "Hello!", "isBanned": false, "isPremium": false, "isPrivate": false, "isVerified": true, "registrationVerified": true, "deactivated": false, "createdAt": "2023-01-01T00:00:00Z"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid username"
// @Failure      404  {object}  model.ErrorResponse  "Not found - user does not exist"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/user/username/{username} [get]
func (uc *UsersClient) GetUserByUsernameHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")
		if username == "" {
			uc.logger.Errorf("Missing username in path")
			c.JSON(http.StatusBadRequest, gin.H{"error": "username is required"})
			return
		}

		uc.logger.Infof("GetUserByUsername request: username=%s", username)

		req := &proto.GetUserByUsernameRequest{
			Username: username,
		}

		resp, err := uc.client.GetUserByUsername(context.Background(), req)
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
			"deactivated":          resp.Deactivated,
			"isAdmin":              resp.IsAdmin,
			"createdAt":            resp.CreatedAt,
		})
	}
}

// @Summary      Search for users
// @Description  Searches for users based on a query string (e.g., username or name) with pagination support.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        query         query  string  true  "Search query (e.g., username or name)"
// @Param        page_size     query  int     false  "Number of results per page (default: 10, max: 50)"
// @Param        next_page_token  query  string  false  "Token for the next page of results"
// @Success      200  {object}  object{users=[]object{user_id=string,name=string,username=string,profile_picture_url=string},next_page_token=string}  "Search results"
// @Success      200  {example}  {"users": [{"user_id": "123", "name": "John Doe", "username": "johndoe", "profile_picture_url": "http://example.com/profile.jpg"}], "next_page_token": "20"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid query or parameters"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/users/search [get]
func (uc *UsersClient) SearchUsersHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Query("query")
		if query == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "query is required"})
			return
		}

		pageSizeStr := c.DefaultQuery("page_size", "10")
		pageSize, err := strconv.Atoi(pageSizeStr)
		if err != nil || pageSize <= 0 || pageSize > 50 {
			pageSize = 10 // Default and cap at 50
		}

		nextPageToken := c.Query("next_page_token")

		uc.logger.Infof("SearchUsers request: query=%s, page_size=%d, next_page_token=%s", query, pageSize, nextPageToken)

		req := &proto.SearchUsersRequest{
			Query: query,
		}

		resp, err := uc.client.SearchUsers(context.Background(), req)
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
			"users": resp.Users,
		})
	}
}

// @Summary      Get top users by follower count
// @Description  Retrieves a list of top users based on their follower count, limited by the specified number.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        limit  query  int  true  "Number of top users to return (default: 10, max: 100)"
// @Success      200  {object}  object{users=[]object{user_id=string,name=string,username=string,profile_picture_url=string}}  "List of top users"
// @Success      200  {example}  {"users": [{"user_id": "123", "name": "John Doe", "username": "johndoe", "profile_picture_url": "http://example.com/profile.jpg"}]}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - invalid limit"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/users/top [get]
func (uc *UsersClient) GetTopUsersByFollowersHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get and validate the limit parameter
		limitStr := c.DefaultQuery("limit", "10") // Default to 10 if not provided
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 || limit > 100 { // Cap at 100 to prevent abuse
			limit = 10 // Default limit
		}

		uc.logger.Infof("GetTopUsersByFollowers request: limit=%d", limit)

		// Prepare the request
		req := &proto.GetTopUsersByFollowersRequest{
			Limit: int32(limit),
		}

		// Call the gRPC service
		resp, err := uc.client.GetTopUsersByFollowers(context.Background(), req)
		if err != nil {
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		// Return the response
		c.JSON(http.StatusOK, gin.H{
			"users": resp.Users,
		})
	}
}

// @Summary      Update user profile
// @Description  Updates the user's profile information, including name, username, email, password, gender, profile picture, date of birth, and background banner. A modal is provided for editing, and validation is the same as in the registration process.
// @Tags         Users
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        user_id           formData  string  true  "User ID"
// @Param        name              formData  string  true  "User's full name"
// @Param        username          formData  string  true  "User's unique username"
// @Param        email             formData  string  true  "User's email address"
// @Param        password          formData  string  false  "User's password (optional)"
// @Param        gender            formData  string  true  "User's gender (e.g., male, female)"
// @Param        date_of_birth     formData  string  true  "User's date of birth in YYYY-MM-DD format"
// @Param        profile_picture   formData  file    false  "Profile picture image (jpg, png, jpeg, max 5MB, optional)"
// @Param        banner            formData  file    false  "Banner image (jpg, png, jpeg, max 5MB, optional)"
// @Success      200  {object}  object{success=bool,message=string}  "Update successful"
// @Success      200  {example}  {"success": true, "message": "Profile updated successfully"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing or invalid fields"
// @Failure      409  {object}  model.ErrorResponse  "Conflict - email or username already exists"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/user/profile [put]
func (uc *UsersClient) UpdateUserProfileHandler(config model.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil { // 10MB max memory for multipart form
			uc.logger.Errorf("Failed to parse multipart form: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
			return
		}

		userId := c.Request.FormValue("user_id")
		name := c.Request.FormValue("name")
		username := c.Request.FormValue("username")
		email := c.Request.FormValue("email")
		password := c.Request.FormValue("password")
		gender := c.Request.FormValue("gender")
		dateOfBirth := c.Request.FormValue("date_of_birth")

		// --- Form Value Validations ---
		var validationErrors []string
		if userId == "" || name == "" || username == "" || email == "" || gender == "" || dateOfBirth == "" {
			validationErrors = append(validationErrors, "Missing required fields.")
		}

		if !isValidName(name) {
			validationErrors = append(validationErrors, "Name must be more than 4 characters and contain no symbols or numbers.")
		}
		if !isValidEmail(email) {
			validationErrors = append(validationErrors, "Invalid email format. Expected format: example@domain.com.")
		}
		if password != "" {
			validPass, passErrors := isValidPassword(password)
			if !validPass {
				validationErrors = append(validationErrors, passErrors...)
			}
		}
		if !isValidGender(gender) {
			validationErrors = append(validationErrors, "Gender must be 'male' or 'female'.")
		}
		validAge, ageErr := isValidAge(dateOfBirth)
		if ageErr != nil {
			validationErrors = append(validationErrors, ageErr.Error())
		} else if !validAge {
			validationErrors = append(validationErrors, "User must be at least 13 years old.")
		}

		if len(validationErrors) > 0 {
			uc.logger.Errorf("Update profile validation failed: %v", validationErrors)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": validationErrors})
			return
		}
		// --- End Form Value Validations ---

		var profilePictureURL, bannerURL string
		profilePicture, profileHeader, err := c.Request.FormFile("profile_picture")
		if err == nil {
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
			profilePictureURL, err = uc.supabase.UploadUserFile(c, profilePicture, profileHeader.Filename, email)
			if err != nil {
				uc.logger.Errorf("Failed to upload profile picture: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile picture"})
				return
			}
		} // No error handling if file is not provided, keeping existing URL

		banner, bannerHeader, err := c.Request.FormFile("banner")
		if err == nil {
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
			bannerURL, err = uc.supabase.UploadUserFile(c, banner, bannerHeader.Filename, email)
			if err != nil {
				uc.logger.Errorf("Failed to upload banner image: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner image"})
				return
			}
		} // No error handling if file is not provided, keeping existing URL

		req := &proto.UpdateUserProfileRequest{
			UserId:            userId,
			Name:              name,
			Username:          username,
			Email:             email,
			Password:          password,
			Gender:            gender,
			DateOfBirth:       dateOfBirth,
			ProfilePictureUrl: profilePictureURL, // Empty string if no file uploaded
			BannerUrl:         bannerURL,         // Empty string if no file uploaded
		}

		uc.logger.Infof("UpdateUserProfile request: userId=%s", userId)

		resp, err := uc.client.UpdateUserProfile(context.Background(), req)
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
			"success": resp.Success,
			"message": resp.Message,
		})
	}
}

// @Summary      Explore users
// @Description  Searches for users based on a query string using Damerau-Levenshtein distance, with pagination support.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        query         query  string  true  "Search query (e.g., name or username)"
// @Param        limit         query  int     true  "Number of results to return (must be positive, max 50)"
// @Param        next_page_token  query  string  false  "Token for the next page of results"
// @Success      200  {object}  object{users=[]object{user_id=string,name=string,username=string,profile_picture_url=string},next_page_token=string}  "List of matching users"
// @Success      200  {example}  {"users": [{"user_id": "123", "name": "John Doe", "username": "johndoe", "profile_picture_url": "http://example.com/profile.jpg"}], "next_page_token": "20"}
// @Failure      400  {object}  model.ErrorResponse  "Bad request - missing query or invalid limit"
// @Failure      500  {object}  model.ErrorResponse  "Internal server error"
// @Router       /api/users/explore [get]
func (uc *UsersClient) ExploreUsersHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Query("query")
		if query == "" {
			uc.logger.Error("Missing query in ExploreUsersRequest")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Query is required"})
			return
		}

		var page int64
		var pageSize int64

		limitStr := c.DefaultQuery("limit", "10")
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 || limit > 50 {
			uc.logger.Error("Invalid limit in ExploreUsersRequest")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Limit must be positive and not exceed 50"})
			return
		}

		if c.Query("page") != "" {
			page, err = strconv.ParseInt(c.Query("page"), 10, 32)
			if err != nil || page < 1 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
				return
			}
		}

		if c.Query("page_size") != "" {
			pageSize, err = strconv.ParseInt(c.Query("page_size"), 10, 32)
			if err != nil || pageSize < 1 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page_size"})
				return
			}
			if pageSize != 25 && pageSize != 30 && pageSize != 35 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be 25, 30, or 35"})
				return
			}
		}

		var nextPageToken *string
		if token := c.Query("next_page_token"); token != "" {
			nextPageToken = &token
		}

		uc.logger.Debugf("Exploring users: query=%s, limit=%d, next_page_token=%v", query, limit, nextPageToken)

		req := &proto.ExploreUsersRequest{
			Query: query,
			Limit: int32(limit),
			Pagination: &proto.UsersPaginationRequest{
				Page:     int32(page),
				PageSize: int32(pageSize),
			},
		}

		resp, err := uc.client.ExploreUsers(context.Background(), req)
		if err != nil {
			uc.logger.Errorf("Failed to explore users: %v", err)
			if st, ok := status.FromError(err); ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"users": resp.Users,
		})
	}
}
