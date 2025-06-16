package repository

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/torpadeka/ay-com/users-service/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *model.User) (int, error) {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return 0, err
	}
	return user.ID, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id int) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetVerificationCode(ctx context.Context, userID, code string, used bool, expiresAt time.Time) (*model.VerificationCode, error) {
	var verificationCode model.VerificationCode
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND code = ? AND used = ? AND expires_at > ?",
			userID, code, used, expiresAt).
		First(&verificationCode).Error; err != nil {
		return nil, err
	}
	return &verificationCode, nil
}

func (r *UserRepository) UpdateVerificationCode(ctx context.Context, verificationCode *model.VerificationCode) error {
	return r.db.WithContext(ctx).Save(verificationCode).Error
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", user.ID).
		Updates(user).Error
}

func (r *UserRepository) CreateVerificationCode(ctx context.Context, verificationCode *model.VerificationCode) error {
	return r.db.WithContext(ctx).Create(verificationCode).Error
}

func (r *UserRepository) DeleteUnusedVerificationCodes(ctx context.Context, userID int) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND used = ?", userID, false).
		Delete(&model.VerificationCode{}).Error
}

func (r *UserRepository) DeleteVerificationCode(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&model.VerificationCode{}, id).Error
}

func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetGoogleAuthByGoogleID(ctx context.Context, googleID string) (*model.GoogleAuth, error) {
	var googleAuth model.GoogleAuth
	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("google_id = ?", googleID).
		First(&googleAuth).Error; err != nil {
		return nil, err
	}
	return &googleAuth, nil
}

func (r *UserRepository) CreateGoogleAuth(ctx context.Context, googleAuth *model.GoogleAuth) (int, error) {
	if err := r.db.WithContext(ctx).Create(googleAuth).Error; err != nil {
		return 0, err
	}
	return googleAuth.ID, nil
}

func (r *UserRepository) GetRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	var refreshToken model.RefreshToken
	if err := r.db.WithContext(ctx).
		Where("token = ? AND expires_at > ?", token, time.Now()).
		First(&refreshToken).Error; err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (r *UserRepository) CreateRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error {
	refreshToken := &model.RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return r.db.WithContext(ctx).Create(refreshToken).Error
}

func (r *UserRepository) UpdateRefreshToken(ctx context.Context, token string, newToken string, expiry time.Time) error {
	return r.db.WithContext(ctx).
		Model(&model.RefreshToken{}).
		Where("token = ?", token).
		Updates(map[string]interface{}{
			"token":      newToken,
			"expires_at": expiry,
		}).Error
}

func (r *UserRepository) GetFollowers(ctx context.Context, userID int) ([]*model.User, error) {
	var followers []*model.User
	if err := r.db.WithContext(ctx).
		Raw("SELECT u.* FROM users u JOIN follows f ON u.id = f.follower_id WHERE f.following_id = ?", userID).
		Scan(&followers).Error; err != nil {
		return nil, err
	}
	return followers, nil
}

func (r *UserRepository) GetFollowing(ctx context.Context, userID int) ([]*model.User, error) {
	var following []*model.User
	if err := r.db.WithContext(ctx).
		Raw("SELECT u.* FROM users u JOIN follows f ON u.id = f.following_id WHERE f.follower_id = ?", userID).
		Scan(&following).Error; err != nil {
		return nil, err
	}
	return following, nil
}

func (r *UserRepository) FollowUser(ctx context.Context, followerID, followingID int) error {
	follow := &model.Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := r.db.WithContext(ctx).Where("follower_id = ? AND following_id = ?", followerID, followingID).
		FirstOrCreate(follow).Error; err != nil {
		return err
	}
	return nil
}

func (r *UserRepository) UnfollowUser(ctx context.Context, followerID, followingID int) error {
	return r.db.WithContext(ctx).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Delete(&model.Follow{}).Error
}

func (r *UserRepository) CheckFollowStatus(ctx context.Context, followerID, followingID int) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&model.Follow{}).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// New method for SearchUsers
func (r *UserRepository) SearchUsers(ctx context.Context, query string) ([]*model.User, error) {
	var users []*model.User
	var offset int

	// Build the query with ILIKE for case-insensitive search
	query = "%" + query + "%"
	err := r.db.WithContext(ctx).
		Where("username ILIKE ? OR name ILIKE ?", query, query).
		Limit(10).
		Offset(offset).
		Find(&users).Error
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) GetTopUsersByFollowers(ctx context.Context, limit int) ([]*model.User, error) {
	var users []*model.User
	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("users.*, COUNT(follows.follower_id) as follower_count").
		Joins("LEFT JOIN follows ON follows.following_id = users.id").
		Group("users.id").
		Order("follower_count DESC").
		Limit(limit).
		Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

// ExploreUsers performs a fuzzy search for users, tolerating typos.
// It returns a list of users ranked by relevance, limited by the `limit` parameter.
func (r *UserRepository) ExploreUsers(ctx context.Context, query string, limit int) ([]*model.User, error) {
	var allUsers []*model.User

	// 1. Fetch a broad, relevant set of candidate users, dynamically calculating their follower count.
	if err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("users.*, COUNT(follows.follower_id) as follower_count").
		Joins("LEFT JOIN follows ON follows.following_id = users.id").
		Group("users.id").
		Order("follower_count DESC").
		Limit(1000).
		Find(&allUsers).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch initial user set: %w", err)
	}

	if query == "" {
		if len(allUsers) > limit {
			return allUsers[:limit], nil
		}
		return allUsers, nil
	}

	query = strings.ToLower(query)

	type UserRelevance struct {
		User          *model.User
		Distance      int
		IsSubstring   bool
		FollowerCount int
	}
	var rankedUsers []UserRelevance

	// 2. Calculate distance and filter out irrelevant results.
	for _, user := range allUsers {
		username := strings.ToLower(user.Username)
		name := strings.ToLower(user.Name)

		// --- NEW: Relevance Threshold Logic ---
		// Determine a max allowed distance based on query length to filter bad matches.
		var maxAllowedDistance int
		queryLen := len(query)
		if queryLen <= 4 {
			maxAllowedDistance = 1
		} else if queryLen <= 8 {
			maxAllowedDistance = 2
		} else {
			maxAllowedDistance = 3
		}

		usernameDist := damerauLevenshtein(query, username)
		nameDist := damerauLevenshtein(query, name)
		minDist := min(usernameDist, nameDist)

		isSubstring := strings.Contains(username, query) || strings.Contains(name, query)

		// Only include users that are either a substring match or within the distance threshold.
		if isSubstring || minDist <= maxAllowedDistance {
			rankedUsers = append(rankedUsers, UserRelevance{
				User:          user,
				Distance:      minDist,
				IsSubstring:   isSubstring,
				FollowerCount: len(user.Followers),
			})
		}
	}

	// 3. Sort the filtered, relevant users.
	sort.Slice(rankedUsers, func(i, j int) bool {
		// Rule 1: Prioritize exact substring matches.
		if rankedUsers[i].IsSubstring != rankedUsers[j].IsSubstring {
			return rankedUsers[i].IsSubstring
		}
		// Rule 2: Sort by edit distance.
		if rankedUsers[i].Distance != rankedUsers[j].Distance {
			return rankedUsers[i].Distance < rankedUsers[j].Distance
		}
		// Rule 3: Tie-break with follower count.
		return rankedUsers[i].FollowerCount > rankedUsers[j].FollowerCount
	})

	// 4. Build the final result slice, respecting the 'limit' parameter.
	var results []*model.User
	resultCount := min(limit, len(rankedUsers))
	for i := 0; i < resultCount; i++ {
		results = append(results, rankedUsers[i].User)
	}

	return results, nil
}

// ExploreUsersWithPagination handles paginated fuzzy search for users using Damerau-Levenshtein.
func (r *UserRepository) ExploreUsersWithPagination(ctx context.Context, query string, page int, pageSize int, nextPageToken string) ([]*model.User, string, int64, error) {
	var allUsers []*model.User

	// 1. Fetch a broad, relevant set of candidate users, dynamically calculating their follower count.
	if err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("users.*, COUNT(follows.follower_id) as follower_count").
		Joins("LEFT JOIN follows ON follows.following_id = users.id").
		Group("users.id").
		Order("follower_count DESC").
		Limit(1000).
		Find(&allUsers).Error; err != nil {
		return nil, "", 0, fmt.Errorf("failed to fetch initial user set: %w", err)
	}

	if query == "" {
		totalItems := int64(len(allUsers))
		startIdx := (page - 1) * pageSize
		endIdx := min(startIdx+pageSize, len(allUsers))
		if startIdx >= len(allUsers) {
			return []*model.User{}, "", totalItems, nil
		}
		results := allUsers[startIdx:endIdx]
		nextToken := ""
		if endIdx < len(allUsers) {
			nextToken = strconv.Itoa(allUsers[endIdx-1].ID)
		}
		return results, nextToken, totalItems, nil
	}

	query = strings.ToLower(query)

	type UserRelevance struct {
		User          *model.User
		Distance      int
		IsSubstring   bool
		FollowerCount int
	}
	var rankedUsers []UserRelevance

	// 2. Calculate distance and filter out irrelevant results using Damerau-Levenshtein.
	for _, user := range allUsers {
		username := strings.ToLower(user.Username)
		name := strings.ToLower(user.Name)

		// Relevance Threshold Logic (unchanged)
		var maxAllowedDistance int
		queryLen := len(query)
		if queryLen <= 4 {
			maxAllowedDistance = 1
		} else if queryLen <= 8 {
			maxAllowedDistance = 2
		} else {
			maxAllowedDistance = 3
		}

		usernameDist := damerauLevenshtein(query, username)
		nameDist := damerauLevenshtein(query, name)
		minDist := min(usernameDist, nameDist)

		isSubstring := strings.Contains(username, query) || strings.Contains(name, query)

		if isSubstring || minDist <= maxAllowedDistance {
			rankedUsers = append(rankedUsers, UserRelevance{
				User:          user,
				Distance:      minDist,
				IsSubstring:   isSubstring,
				FollowerCount: len(user.Followers), // Note: Ensure Followers is loaded or use follower_count
			})
		}
	}

	// 3. Sort the filtered, relevant users using Damerau-Levenshtein criteria.
	sort.Slice(rankedUsers, func(i, j int) bool {
		if rankedUsers[i].IsSubstring != rankedUsers[j].IsSubstring {
			return rankedUsers[i].IsSubstring
		}
		if rankedUsers[i].Distance != rankedUsers[j].Distance {
			return rankedUsers[i].Distance < rankedUsers[j].Distance
		}
		return rankedUsers[i].FollowerCount > rankedUsers[j].FollowerCount
	})

	// 4. Apply pagination
	totalItems := int64(len(rankedUsers))
	startIdx := 0
	if nextPageToken != "" {
		lastID, err := strconv.Atoi(nextPageToken)
		if err != nil {
			return nil, "", 0, fmt.Errorf("invalid next_page_token: %w", err)
		}
		for i, user := range rankedUsers {
			if user.User.ID == lastID {
				startIdx = i + 1
				break
			}
		}
	} else {
		startIdx = (page - 1) * pageSize
	}

	endIdx := min(startIdx+pageSize, len(rankedUsers))
	if startIdx >= len(rankedUsers) {
		return []*model.User{}, "", totalItems, nil
	}
	results := make([]*model.User, 0, pageSize)
	for i := startIdx; i < endIdx; i++ {
		results = append(results, rankedUsers[i].User)
	}

	// Generate next_page_token if more results exist
	nextToken := ""
	if endIdx < len(rankedUsers) {
		nextToken = strconv.Itoa(rankedUsers[endIdx-1].User.ID)
	}

	return results, nextToken, totalItems, nil
}

// damerauLevenshtein calculates the Damerau-Levenshtein distance between two strings.
func damerauLevenshtein(s1, s2 string) int {
	m, n := len(s1), len(s2)
	if m == 0 {
		return n
	}
	if n == 0 {
		return m
	}
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := 0; i <= m; i++ {
		dp[i][0] = i
	}
	for j := 0; j <= n; j++ {
		dp[0][j] = j
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			cost := 1
			if s1[i-1] == s2[j-1] {
				cost = 0
			}
			dp[i][j] = min(
				dp[i-1][j]+1,
				dp[i][j-1]+1,
				dp[i-1][j-1]+cost,
			)
			if i > 1 && j > 1 && s1[i-1] == s2[j-2] && s1[i-2] == s2[j-1] {
				dp[i][j] = min(dp[i][j], dp[i-2][j-2]+cost)
			}
		}
	}
	return dp[m][n]
}

// min returns the minimum of a variable number of integers.
func min(vars ...int) int {
	if len(vars) == 0 {
		return 0
	}
	minVal := vars[0]
	for _, v := range vars {
		if v < minVal {
			minVal = v
		}
	}
	return minVal
}
