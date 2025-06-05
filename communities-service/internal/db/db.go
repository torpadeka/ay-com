package db

import (
	"fmt"

	"github.com/torpadeka/ay-com/communities-service/internal/logger"
	"github.com/torpadeka/ay-com/communities-service/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(dsn string, logger *logger.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("Failed to connect to database: " + err.Error())
		return nil, err
	}

	if err := db.Exec(`
		DO $$ BEGIN
			CREATE TYPE community_status_enum AS ENUM ('PENDING', 'APPROVED', 'REJECTED');
		EXCEPTION
			WHEN duplicate_object THEN NULL;
		END $$;
	`).Error; err != nil {
		return nil, fmt.Errorf("failed to create enum types: %v", err)
	}

	if err := db.Exec(`
		DO $$ BEGIN
			CREATE TYPE community_role_enum AS ENUM ('OWNER', 'MODERATOR', 'MEMBER');
		EXCEPTION
			WHEN duplicate_object THEN NULL;
		END $$;
	`).Error; err != nil {
		return nil, fmt.Errorf("failed to create enum types: %v", err)
	}

	err = db.AutoMigrate(
		&model.Community{},
		&model.CommunityCategory{},
		&model.CommunityMember{},
		&model.CommunityJoinRequest{},
		&model.CommunityCategoryMapping{},
	)

	if err != nil {
		logger.Error("Failed to run migrations: " + err.Error())
		return nil, err
	}

	logger.Info("Connected to PostgreSQL database and ran migrations")
	return db, nil
}
