package dao

import (
	"homework/internal/model"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

//func InitDB() {
//	var err error
//	DB, err = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN), &gorm.Config{})
//	if err != nil {
//		log.Fatal("failed to connect database:", err)
//	}
//	DB.AutoMigrate(&model.User{})
//}

func InitMySQL(dsn string) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	// 连接池设置（非常重要）
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db
	DB.AutoMigrate(&model.User{})
	DB.AutoMigrate(&model.Blog{})
	DB.AutoMigrate(&model.Comment{})
}
