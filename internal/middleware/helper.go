package middleware

import (
	"Oasis-Go/internal/api/auth"
	"context"
)

func GetProfileClaims(ctx context.Context) (auth.ProfileClaims, bool) {
	claims, ok := ctx.Value(ProfileContextKey).(auth.ProfileClaims)
	return claims, ok
}
