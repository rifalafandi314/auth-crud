package configs

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB
var JWT_SECRET []byte

func SetupDB() {
	err := godotenv.Load()
	if err != nil {
		panic("env not load.")
	}

	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	driver := os.Getenv("DB_DRIVER")

	JWT_SECRET = []byte(os.Getenv("JWT_SECRET_KEY"))

	if driver == "postgres" {
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s TimeZone=Asia/Jakarta",
			host, user, password, dbname, port,
		)

		database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			panic("database postgre not connect")
		}

		DB = database
	}else if driver == "mysql" {
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			user, password, host, password, dbname,
		)		
	
  		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			panic("database mysql not connect.")
		}

		DB = db
	}
	fmt.Println("database connected")
}