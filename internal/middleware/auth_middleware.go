package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/internships-backend/test-backend-GoshaMak/internal/usecase"
)

func AuthMiddleware(jwtKey []byte) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		op := "auth middleware"
		header := ctx.GetHeader("Authorization")
		if header == "" {
			slog.Debug(op, "err", "empty header")
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": gin.H{
					"code":    http.StatusUnauthorized,
					"message": "unauthorized"},
				},
			)
			return
		}

		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) {
			slog.Debug(op, "err", "no bearer prefix")
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": gin.H{
					"code":    http.StatusUnauthorized,
					"message": "unauthorized"},
				},
			)
			return
		}

		tokenString := strings.TrimPrefix(header, prefix)
		if tokenString == "" {
			slog.Debug(op, "err", "empty token string")
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": gin.H{
					"code":    http.StatusUnauthorized,
					"message": "unauthorized"},
				},
			)
			return
		}

		claims := &usecase.JWTClaims{}

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("invalid signing method")
				}
				return jwtKey, nil
			})

		if err != nil || !token.Valid {
			slog.Debug(op, "err", err, "token state", token.Valid)
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": gin.H{
					"code":    http.StatusUnauthorized,
					"message": "unauthorized"},
				},
			)
			return
		}

		if claims.Issuer != "auth-service" {
			slog.Debug(op, "err", "invalid issuer")
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": gin.H{
					"code":    http.StatusUnauthorized,
					"message": "unauthorized"},
				},
			)
			return
		}

		uid, err := uuid.Parse(claims.Subject)
		if err != nil {
			slog.Debug(op, "err", "invalid subject")
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"error": gin.H{
					"code":    http.StatusUnauthorized,
					"message": "unauthorized"},
				},
			)
			return
		}
		ctx.Set("userID", uid)
		ctx.Set("role", claims.Role)

		slog.Debug(op, "desc", "passed")
		ctx.Next()
	}
}
