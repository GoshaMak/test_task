package usecase

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateJWT(t *testing.T) {
	jwtKey := []byte("test-secret-key")

	tests := []struct {
		name    string
		id      string
		role    string
		wantErr bool
	}{
		{
			name:    "successful",
			id:      "user-123",
			role:    "user",
			wantErr: false,
		},
		{
			name:    "successful with admin role",
			id:      "admin-456",
			role:    "admin",
			wantErr: false,
		},
		{
			name:    "successful with empty role",
			id:      "user-789",
			role:    "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenString, err := GenerateJWT(jwtKey, tt.id, tt.role)

			if (err != nil) != tt.wantErr {
				t.Error("expected error, got nil")
			} else {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				if tokenString == "" {
					t.Error("expected non-empty token string")
				}

				token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (any, error) {
					return jwtKey, nil
				})
				if err != nil {
					t.Errorf("failed to parse generated token: %v", err)
				}

				if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
					if claims.Subject != tt.id {
						t.Errorf("expected subject %v, got %v", tt.id, claims.Subject)
					}
					if claims.Role != tt.role {
						t.Errorf("expected role %v, got %v", tt.role, claims.Role)
					}
					if claims.Issuer != "auth-service" {
						t.Errorf("expected issuer 'auth-service', got %v", claims.Issuer)
					}
					if len(claims.Audience) != 1 || claims.Audience[0] != "service" {
						t.Errorf("expected audience ['service'], got %v", claims.Audience)
					}
					if claims.ExpiresAt.Time.Before(time.Now()) {
						t.Error("token should not be expired")
					}
				} else {
					t.Error("token is not valid")
				}
			}
		})
	}
}
