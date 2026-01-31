package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDatabase() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Cannot ping database:", err)
	}

	DB = db
	fmt.Println("Database connected successfully 🚀")
}

////package config
////
////import (
////	"fmt"
////	"log"
////
////	"gorm.io/driver/postgres"
////	"gorm.io/gorm"
////)
////
////var DB *gorm.DB
////
////func ConnectDatabase() {
////	dsn := "host=localhost user=postgres password=postgres dbname=go_crud port=5432 sslmode=disable TimeZone=Asia/Kolkata"
////
////	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
////	if err != nil {
////		log.Fatal("Failed to connect to database!")
////	}
////
////	DB = database
////	fmt.Println("Database connected successfully")
////}
//
//package config
//
//import (
//	"fmt"
//	"log"
//	"os"
//
//	"github.com/joho/godotenv"
//	"gorm.io/driver/postgres"
//	"gorm.io/gorm"
//)
//
//var DB *gorm.DB
//
//func ConnectDatabase() {
//	err := godotenv.Load()
//	if err != nil {
//		log.Fatal("Error loading .env file")
//	}
//
//	dsn := fmt.Sprintf(
//		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
//		os.Getenv("DB_HOST"),
//		os.Getenv("DB_USER"),
//		os.Getenv("DB_PASSWORD"),
//		os.Getenv("DB_NAME"),
//		os.Getenv("DB_PORT"),
//		os.Getenv("DB_SSLMODE"),
//		os.Getenv("DB_TIMEZONE"),
//	)
//
//	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
//	if err != nil {
//		log.Fatal("Failed to connect to database!")
//	}
//
//	DB = database
//	fmt.Println("Database connected successfully 🚀")
//}
