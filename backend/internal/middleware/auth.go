// Package middleware — промежуточные обработчики HTTP: авторизация, роли, CORS.
package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/httpx"
	"github.com/edumatch/backend/internal/services"
	"github.com/gin-gonic/gin"
)

// AuthRequired проверяет JWT из заголовка Authorization и кладёт user_id и role в контекст.
func AuthRequired(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			httpx.Error(c, apperr.Unauthorized("нужно войти в систему"))
			return
		}
		claims, err := services.ParseToken(secret, strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			httpx.Error(c, err)
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// RequireRole пропускает только пользователей с одной из указанных ролей.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(roles, httpx.Role(c)) {
			httpx.Error(c, apperr.Forbidden("недостаточно прав для этого действия"))
			return
		}
		c.Next()
	}
}

// CORS разрешает запросы только с адресов из ALLOWED_ORIGINS.
func CORS(allowed []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && (slices.Contains(allowed, "*") || slices.Contains(allowed, origin)) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// UUIDParams отклоняет запросы, где параметр пути вида :id/:roleId не является UUID,
// чтобы мусорный идентификатор давал 404, а не ошибку базы данных.
func UUIDParams(except ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, p := range c.Params {
			if slices.Contains(except, p.Key) || !strings.HasSuffix(strings.ToLower(p.Key), "id") {
				continue
			}
			if !isUUID(p.Value) {
				httpx.Error(c, apperr.NotFound("объект не найден: неверный идентификатор"))
				return
			}
		}
		c.Next()
	}
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
				return false
			}
		}
	}
	return true
}
