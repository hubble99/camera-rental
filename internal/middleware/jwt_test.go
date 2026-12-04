package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"camera-rental/internal/domain"
	"camera-rental/internal/helper"
	"camera-rental/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "test-secret"

// newRouter: satu route biasa (wajib login) dan satu route admin, sama seperti di main.go.
func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }

	auth := r.Group("", middleware.JWTAuth(testSecret))
	auth.GET("/me", ok)
	admin := auth.Group("/admin", middleware.AdminOnly())
	admin.GET("/revenue", ok)
	return r
}

func token(t *testing.T, role, secret string, ttl time.Duration) string {
	t.Helper()
	tok, err := helper.GenerateToken(1, "x@example.com", role, secret, ttl)
	require.NoError(t, err)
	return tok
}

func get(r *gin.Engine, path, authHeader string) int {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestJWTAuthAndAdminOnly(t *testing.T) {
	r := newRouter()
	userTok := token(t, domain.RoleUser, testSecret, time.Hour)
	adminTok := token(t, domain.RoleAdmin, testSecret, time.Hour)

	tests := []struct {
		name   string
		path   string
		header string
		want   int
	}{
		{"tanpa header", "/me", "", http.StatusUnauthorized},
		{"token asal-asalan", "/me", "Bearer abc.def.ghi", http.StatusUnauthorized},
		{"token ditandatangani secret lain (palsu)", "/me", "Bearer " + token(t, domain.RoleAdmin, "secret-hacker", time.Hour), http.StatusUnauthorized},
		{"token kedaluwarsa", "/me", "Bearer " + token(t, domain.RoleUser, testSecret, -time.Minute), http.StatusUnauthorized},
		{"token valid", "/me", "Bearer " + userTok, http.StatusOK},
		{"token valid tanpa prefix Bearer", "/me", userTok, http.StatusOK},
		{"user biasa ke route admin", "/admin/revenue", "Bearer " + userTok, http.StatusForbidden},
		{"admin ke route admin", "/admin/revenue", "Bearer " + adminTok, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, get(r, tt.path, tt.header))
		})
	}
}
