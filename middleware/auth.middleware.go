package middleware

import (
	"auth-crud/configs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)


func AuthMiddleware() gin.HandlerFunc {
	return  func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing token",
			})
			ctx.Abort()
			return 
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return configs.JWT_SECRET, nil
		})
		 if err != nil || !token.Valid{
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})
			 ctx.Abort()
			return 
		 }
		
		 claims := token.Claims.(jwt.MapClaims)
		 ctx.Set("userRole", claims["role"])
		 ctx.Set("userID", claims["user_id"])
		 ctx.Next()
	}

}

func AdminOnly() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		roleVal, exists := ctx.Get("userRole")
		if !exists {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": "access denied",
			})
			ctx.Abort()
			return 
		}

		roleStr, ok := roleVal.(string)
		if !ok {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": "access denied",
			})
			ctx.Abort()
			return 
		}

		if strings.ToLower(roleStr) != "admin" {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": "access denied",
			})
			ctx.Abort()
			return 
		}

		ctx.Next()
	}
}