package middleware

import (
	"Oasis-Go/internal/api/auth"
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const ProfileContextKey contextKey = "profileContext"

func AuthMiddleware(jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
				return
			}

			tokenString := parts[1]
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
				}
				return jwtSecret, nil
			})

			if err != nil {
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "Invalid token claims", http.StatusUnauthorized)
				return
			}

			profileIDFloat, ok1 := claims["profile_id"].(float64)
			privilegeFloat, ok2 := claims["privilege"].(float64)
			if !ok1 || !ok2 {
				http.Error(w, "Malformed token claims", http.StatusUnauthorized)
				return
			}

			pCtx := auth.ProfileClaims{
				ProfileID: int32(profileIDFloat),
				Privilege: int32(privilegeFloat),
			}

			ctx := context.WithValue(r.Context(), ProfileContextKey, pCtx)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequirePrivilege(minPrivilege int32) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			pCtx, ok := r.Context().Value(ProfileContextKey).(auth.ProfileClaims)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if pCtx.Privilege < minPrivilege {
				http.Error(w, "Insufficient privilege", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
