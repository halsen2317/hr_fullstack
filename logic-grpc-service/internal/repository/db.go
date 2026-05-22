package repository

import (
	"logic-grpc-service/config"
	"logic-grpc-service/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(cfg *config.DatabaseConfig) error {
	var err error
	DB, err = gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}

	return DB.AutoMigrate(
		&model.User{},
		&model.CandidateProfile{},
		&model.Job{},
		&model.Resume{},
		&model.JobApplication{},
		&model.AIChatRecord{},
	)
}
