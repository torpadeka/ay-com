package db

import (
	"fmt"

	"github.com/torpadeka/ay-com/threads-service/internal/logger"
	"github.com/torpadeka/ay-com/threads-service/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(dsn string, logger *logger.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("Failed to connect to database: " + err.Error())
		return nil, err
	}
	// Run raw SQL to create enum types
	if err := db.Exec(`
		DO $$ BEGIN
			CREATE TYPE reply_policy_enum AS ENUM ('Everyone', 'AccountsYouFollow', 'VerifiedAccounts');
		EXCEPTION
			WHEN duplicate_object THEN null;
		END $$;

		DO $$ BEGIN
			CREATE TYPE file_type_enum AS ENUM ('image', 'gif', 'video');
		EXCEPTION
			WHEN duplicate_object THEN null;
		END $$;
	`).Error; err != nil {
		return nil, fmt.Errorf("failed to create enum types: %v", err)
	}

	// Run migrations
	err = db.AutoMigrate(&model.Thread{}, &model.Category{}, &model.Poll{}, &model.PollOption{}, &model.PollVote{}, &model.File{}, &model.Like{}, &model.Bookmark{}, &model.Mention{}, &model.Hashtag{})
	if err != nil {
		logger.Error("Failed to run migrations: " + err.Error())
		return nil, err
	}

	logger.Info("Connected to PostgreSQL database and ran migrations")
	return db, nil
}
