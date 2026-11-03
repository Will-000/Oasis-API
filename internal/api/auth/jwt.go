package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secretKey     []byte
	tokenDuration time.Duration
}

func NewJWTManager(secretKey []byte, duration time.Duration) *JWTManager {
	return &JWTManager{
		secretKey:     secretKey,
		tokenDuration: duration,
	}
}

func (m *JWTManager) SignProfileToken(claims ProfileClaims) (string, error) {
	jwtClaims := jwt.MapClaims{
		"profile_id": claims.ProfileID,
		"privilege":  claims.Privilege,
		"exp":        time.Now().Add(m.tokenDuration).Unix(),
		"iat":        time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims)
	return token.SignedString(m.secretKey)
}

func (m *JWTManager) VerifyProfileToken(tokenStr string) (*ProfileClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.secretKey, nil
	})

	if err != nil {
		return nil, errors.New("invalid or expired token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims format")
	}

	profileIDFloat, ok1 := claims["profile_id"].(float64)
	privilegeFloat, ok2 := claims["privilege"].(float64)
	if !ok1 || !ok2 {
		return nil, errors.New("malformed token claims")
	}

	return &ProfileClaims{
		ProfileID: int32(profileIDFloat),
		Privilege: int32(privilegeFloat),
	}, nil
}
