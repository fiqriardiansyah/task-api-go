package config

//
//import (
//	"github.com/joho/godotenv"
//	"os"
//)
//
//type EnvConfig struct {
//	DbName        string
//	DbUsername    string
//	DbPassword    string
//	DbPort        string
//	DbHost        string
//	ConnectionStr string
//}
//
//func LoadEnvConfig() EnvConfig {
//	err := godotenv.Load()
//	if err != nil {
//		panic("Error loading .env file")
//	}
//
//	return EnvConfig{
//		DbName:        os.Getenv("DB_NAME"),
//		DbUsername:    os.Getenv("DB_USERNAME"),
//		DbHost:        os.Getenv("DB_HOST"),
//		DbPassword:    os.Getenv("DB_PASS"),
//		DbPort:        os.Getenv("DB_PORT"),
//		ConnectionStr: os.Getenv("CONNECTION_STR"),
//	}
//}
