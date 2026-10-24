package util

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

type contextKey string

const userCtxKey contextKey = "oasis_user_auth"

type UserClaims struct {
	UserID int32  `json:"user_id"`
	Role   string `json:"role"`
}

func InjectUser(ctx context.Context, claims UserClaims) context.Context {
	return context.WithValue(ctx, userCtxKey, claims)
}

func UserFromContext(ctx context.Context) (UserClaims, bool) {
	claims, ok := ctx.Value(userCtxKey).(UserClaims)
	return claims, ok
}

func GeneratePassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func VerifyPassword(hashedPassword string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err != nil
}
