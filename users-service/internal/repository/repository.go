package repository

import (
	"context"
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
