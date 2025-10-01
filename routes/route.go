package routes

import (
	"auth-crud/controllers/auth_controller"
	"auth-crud/controllers/book_controller"
	"auth-crud/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoute(r *gin.Engine){

	r.POST("/register", auth_controller.RegisterUser)
	r.POST("/login", auth_controller.LoginUser)
	
	bookRoute := r.Group("/books")
	{
		bookRoute.Use(middleware.AuthMiddleware())
		bookRoute.GET("/", book_controller.GetBooks)
		bookRoute.GET("/:id", book_controller.GetBooksByID)

		bookRoute.Use(middleware.AuthMiddleware(), middleware.AdminOnly())
		bookRoute.POST("/", book_controller.CreateBooks)
		bookRoute.PUT("/:id", book_controller.UpdatedBooks)
		bookRoute.DELETE("/:id", book_controller.DeleteBooks)
	}
} 