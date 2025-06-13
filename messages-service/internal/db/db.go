package db

import (
	"fmt"

	"github.com/torpadeka/ay-com/messages-service/internal/logger"
	"github.com/torpadeka/ay-com/messages-service/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(dsn string, logger *logger.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Error("Failed to connect to database: " + err.Error())
		return nil, err
	}

	// Define custom types if needed (e.g., for future extensions)
	if err := db.Exec(`
		DO $$ BEGIN
			CREATE TYPE message_status_enum AS ENUM ('sent', 'unsent', 'read');
		EXCEPTION
			WHEN duplicate_object THEN null;
		END $$;
	`).Error; err != nil {
		return nil, fmt.Errorf("failed to create enum types: %v", err)
	}

	// Run migrations for Messages Microservice models
	err = db.AutoMigrate(&model.ChatRoom{}, &model.Message{}, &model.ChatRoomParticipant{})
	if err != nil {
		logger.Error("Failed to run migrations: " + err.Error())
		return nil, err
	}

	logger.Info("Connected to PostgreSQL database and ran migrations")
	return db, nil
}
