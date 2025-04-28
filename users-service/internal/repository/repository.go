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
	if err := r.db.WithContext(ctx).Select("id", "name", "username", "email", "profile_picture_url", "banner_url", "bio").Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Add this method to UserRepository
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

// Add this method to update the VerificationCode
func (r *UserRepository) UpdateVerificationCode(ctx context.Context, verificationCode *model.VerificationCode) error {
	return r.db.WithContext(ctx).Save(verificationCode).Error
}

// Add this method to update the User
func (r *UserRepository) UpdateUser(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", user.ID).
		Update("registration_verified", user.RegistrationVerified).Error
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
