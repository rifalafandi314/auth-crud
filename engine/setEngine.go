package engine

import (
	"auth-crud/configs"
	"auth-crud/models/auth_model"
	"auth-crud/models/book_model"
	"auth-crud/routes"

	"github.com/gin-gonic/gin"
)


func SetEngine() *gin.Engine {
	r := gin.Default()

	configs.SetupDB()
	configs.DB.AutoMigrate(book_model.Book{}, auth_model.User{})

	routes.SetupRoute(r)

	return r
}