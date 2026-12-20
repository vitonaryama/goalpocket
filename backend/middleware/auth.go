package middleware

import (
	"net/http"
	"strings"

	"goalpocket-backend/utils"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey    = "userID"
	ContextUserEmailKey = "userEmail"
)

// AuthMiddleware memvalidasi token Bearer JWT dan menyimpan userID ke Gin context.
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Token autentikasi tidak ditemukan", nil)
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Format token autentikasi harus Bearer <token>", nil)
			c.Abort()
			return
		}

		rawToken := strings.TrimSpace(parts[1])
		if utils.IsTokenRevoked(rawToken) {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Token telah dinonaktifkan (sudah logout). Silakan login kembali.", nil)
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(rawToken, jwtSecret)
		if err != nil {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa", nil)
			c.Abort()
			return
		}

		c.Set("rawToken", rawToken)
		c.Set("tokenExpiresAt", claims.ExpiresAt)
		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextUserEmailKey, claims.Email)
		c.Next()
	}
}

// GetUserID mengambil userID terautentikasi dari Gin context.
func GetUserID(c *gin.Context) (uint64, bool) {
	val, exists := c.Get(ContextUserIDKey)
	if !exists {
		return 0, false
	}
	uid, ok := val.(uint64)
	return uid, ok
}
