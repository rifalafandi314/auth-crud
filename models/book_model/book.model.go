package book_model

import "time"

type Book struct {
	ID uint `json:"id" gorm:"primaryKey;autoIncrement"`
	Title string `form:"title" binding:"required"`
	Author string `form:"author" binding:"required"`
	Year int	`form:"year" binding:"required"`
	CreatedAt time.Time	`json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}