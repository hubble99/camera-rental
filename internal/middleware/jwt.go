package middleware

import (
	"net/http"
	"strings"

	"camera-rental/internal/domain"
	"camera-rental/internal/helper"

	"github.com/gin-gonic/gin"
)

// key untuk menyimpan data user ke context Gin
const (
	userIDKey    = "user_id"
	userEmailKey = "user_email"
	userRoleKey  = "user_role"
)

// JWTAuth memeriksa token pada header `Authorization`. Token boleh ditulis
// mentah atau berawalan "Bearer ". Kalau valid, id, email, dan role disimpan ke context.
func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := strings.TrimSpace(c.GetHeader("Authorization"))
		if token == "" {
			abort(c, http.StatusUnauthorized, "missing authorization header")
			return
		}

		if len(token) > 7 && strings.EqualFold(token[:7], "Bearer ") {
			token = strings.TrimSpace(token[7:])
		}

		claims, err := helper.ParseToken(token, secret)
		if err != nil {
			abort(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		c.Set(userIDKey, claims.UserID)
		c.Set(userEmailKey, claims.Email)
		c.Set(userRoleKey, claims.Role)
		c.Next()
	}
}

// AdminOnly hanya meloloskan request dari user dengan role admin.
// Harus dipasang SETELAH JWTAuth, karena role diambil dari context yang diisi JWTAuth.
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := GetUserRole(c)
		if role != domain.RoleAdmin {
			// 403: sudah login (token valid), tapi tidak punya hak akses
			abort(c, http.StatusForbidden, "akses khusus admin")
			return
		}
		c.Next()
	}
}

// GetUserID mengambil user_id yang disimpan oleh JWTAuth.
func GetUserID(c *gin.Context) (int, bool) {
	v, ok := c.Get(userIDKey)
	if !ok {
		return 0, false
	}

	id, ok := v.(int)
	return id, ok
}

// GetUserEmail mengambil email yang disimpan oleh JWTAuth.
func GetUserEmail(c *gin.Context) (string, bool) {
	v, ok := c.Get(userEmailKey)
	if !ok {
		return "", false
	}

	email, ok := v.(string)
	return email, ok
}

// GetUserRole mengambil role yang disimpan oleh JWTAuth.
func GetUserRole(c *gin.Context) (string, bool) {
	v, ok := c.Get(userRoleKey)
	if !ok {
		return "", false
	}

	role, ok := v.(string)
	return role, ok
}

// abort menghentikan request (handler berikutnya tidak dijalankan) dan mengirim pesan error.
func abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, domain.MessageResponse{Message: message})
}
