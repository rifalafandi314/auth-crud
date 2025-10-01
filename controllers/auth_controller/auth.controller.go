package auth_controller

import (
	"auth-crud/configs"
	"auth-crud/models/auth_model"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)


func RegisterUser(ctx *gin.Context) {
	var input auth_model.User

	if err := ctx.ShouldBind(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	hashedPassword, err := auth_model.HashedPassword(input.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to hash password",
		})
		return
	}

	input.Password = hashedPassword

	if err := configs.DB.Create(&input).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "register user success.",
		"user": gin.H{
			"id": input.ID,
			"username": input.Username,
			"email": input.Email,
			"role": input.Role,
		},
	})
}

func LoginUser(ctx *gin.Context) {
	var input struct {
		Login string `form:"login" json:"login" binding:"required"`
		Password string `form:"password" json:"password" binding:"required"`
	}

	if err := ctx.ShouldBind(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var user auth_model.User
	if err := configs.DB.Where("username = ? OR email = ?", input.Login, input.Login).First(&user).Error; err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid username/email or password" + err.Error(),
		})
		return
	}

	if !auth_model.CheckPasswordHash(input.Password, user.Password) {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid email/username or password",
		})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role": user.Role,
		"exp" : time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(configs.JWT_SECRET)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to generate token",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "login successfull.",
		"token": tokenString,
		"user": gin.H{
			"id": user.ID,
			"username": user.Username,
			"email": user.Email,
			"role": user.Role,
		},
	})

}
