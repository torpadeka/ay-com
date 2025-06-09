package db

import (
	"github.com/torpadeka/ay-com/users-service/internal/logger"
	"github.com/torpadeka/ay-com/users-service/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(dsn string, logger *logger.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("Failed to connect to database: " + err.Error())
		return nil, err
	}

	// Run migrations
	err = db.AutoMigrate(&model.User{}, &model.RefreshToken{}, &model.VerificationCode{}, &model.GoogleAuth{}, &model.Follow{})
	if err != nil {
		logger.Error("Failed to run migrations: " + err.Error())
		return nil, err
	}

	logger.Info("Connected to PostgreSQL database and ran migrations")
	return db, nil
}
