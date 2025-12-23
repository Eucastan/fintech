package middleware

import (
	"net/http"
	"strings"

	"github.com/Eucastan/fintech/internal/config"
	"github.com/Eucastan/fintech/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")
		if header == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Missing auth header"})
			ctx.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid auth format"})
			ctx.Abort()
			return
		}

		userID, role, err := jwt.ParseToken(parts[1], cfg.JWTSecret)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			ctx.Abort()
			return
		}

		ctx.Set("userID", userID)
		ctx.Set("role", role)

		ctx.Next()
	}
}

func GetUser(c *gin.Context) uint {
	id, exists := c.Get("userID")
	if !exists {
		return 0
	}

	if uid, ok := id.(uint); ok {
		return uid
	}

	return 0
}
