package model

import (
	"context"
	"log"
	"path"

	"github.com/hc-psl-cs-group/backend/config"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBConnector struct {
	DB     *gorm.DB
	Config *config.Config
}

var ctx = context.Background()

func Init(prod bool, conf *config.Config) *DBConnector {
	var gormConf gorm.Config
	if prod {
		gormConf = gorm.Config{}
	} else {
		gormConf = gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		}
	}

	db, err := gorm.Open(sqlite.Open(path.Join((*conf).DataDir, "db.db")), &gormConf)
	if err != nil {
		log.Fatal("[DB] Failed to connect to DB with error", err)
	}

	db.Exec("PRAGMA foreign_keys = ON")

	db.AutoMigrate(&User{})
	db.AutoMigrate(&ResponseSet{})
	db.AutoMigrate(&QuestionAnswer{})
	db.AutoMigrate(&LogEvent{})

	return &DBConnector{
		DB:     db,
		Config: conf,
	}
}
