package config

import (
	"fmt"
	"lost-and-found/global"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func initDB() {
	dsn := AppConfig.Database.Host

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}

	sqlDB, err := db.DB()
	global.Db = db
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}

	sqlDB.SetMaxIdleConns(AppConfig.Database.MaxIdle)
	sqlDB.SetMaxOpenConns(AppConfig.Database.MaxConn)
	sqlDB.SetConnMaxIdleTime(time.Hour)
}
