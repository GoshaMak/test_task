package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RoleMiddleware(accessRole string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		op := "role middleware"
		role, ok := ctx.Get("role")
		if !ok {
			slog.Debug(op, "err", "role is missing")
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": gin.H{
					"code":    http.StatusUnauthorized,
					"message": "unauthorized"},
				},
			)
			return
		}

		if role != accessRole {
			slog.Debug(op, "err", "invalid role")
			ctx.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{"error": gin.H{
					"code":    http.StatusForbidden,
					"message": "status forbidden"},
				},
			)
			return
		}

		slog.Debug(op, "desc", "passed")
		ctx.Next()
	}
}
