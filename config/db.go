package config

//
//import (
//	"fmt"
//	"gorm.io/driver/postgres"
//	"gorm.io/gorm"
//	"sync"
//)
//
//var (
//	once sync.Once
//	db   *gorm.DB
//)
//
//func DBConnection(config EnvConfig) *gorm.DB {
//	once.Do(func() {
//
//		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
//			config.DbHost, config.DbUsername, config.DbPassword, config.DbUsername, config.DbPort)
//
//		var err error
//		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
//		if err != nil {
//			panic("❌ Failed to connect to database:" + err.Error())
//		}
//
//	})
//
//	return db
//}
