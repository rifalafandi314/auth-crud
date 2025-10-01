package book_controller

import (
	"auth-crud/configs"
	"auth-crud/models/book_model"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetBooks(ctx *gin.Context){
	var books []book_model.Book

	if err := configs.DB.Find(&books).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"books": books,
	})
}

func GetBooksByID(ctx *gin.Context) {
	id := ctx.Param("id")
	var book book_model.Book

	if err := configs.DB.First(&book, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"book": book,
	})
}

func CreateBooks(ctx *gin.Context) {
	var book book_model.Book

	if err := ctx.ShouldBind(&book); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := configs.DB.Create(&book).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message":"created successfull.",
		"book": book,
	})
}

func UpdatedBooks(ctx *gin.Context){
	id := ctx.Param("id")
	var book book_model.Book

	if err := configs.DB.First(&book, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	var input book_model.Book
	if err := ctx.ShouldBind(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	book.Title = input.Title
	book.Author = input.Author
	book.Year = input.Year

	if err := configs.DB.Save(&book).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":"updated successfull.",
		"book": book,
	})
}

func DeleteBooks(ctx *gin.Context){
	id := ctx.Param("id")
	var books book_model.Book

	if err := configs.DB.First(&books, id).Error; err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := configs.DB.Delete(&books, id).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "deleted successfull.",
	})
}
