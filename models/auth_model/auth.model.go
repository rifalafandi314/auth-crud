package auth_model

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)


type User struct {
	ID uint `json:"id" gorm:"primaryKey;autoIncrement"`
	Username string `form:"username" binding:"required"`
	Email string `form:"email" binding:"required,email" gorm:"unique"`
	Password string `form:"password" binding:"required"`
	Role string `form:"role" gorm:"default:user"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func HashedPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string)  bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}