package login

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type LoginRequest struct {
	ID       *int32  `json:"id"`
	Name     *string `json:"name"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Password string  `json:"password"`
}

type LoginDTO struct {
	ID        int32  `json:"id"`
	Password  string `json:"password"`
	Privilege int32  `json:"privilege"`
}

type Service struct {
	queries   *postgres_db.Queries
	jwtSecret []byte
}

func NewService(q *postgres_db.Queries, jwtSecret string) *Service {
	return &Service{queries: q, jwtSecret: []byte(jwtSecret)}
}

func (s *Service) GenerateToken(userID int32, privilege int32) (string, error) {
	claims := jwt.MapClaims{
		"user_id":   userID,
		"privilege": privilege,
		"exp":       time.Now().Add(30 * time.Minute).Unix(),
		"iat":       time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (string, error) {
	var loginDetails LoginDTO

	if req.Password == "" {
		return "", errors.New("Missing Password.")
	}

	if req.ID != nil {
		tmp, err := s.queries.GetUserAuthByID(ctx, *req.ID)
		if err != nil {
			return "", err
		}

		loginDetails = LoginDTO{
			ID:        tmp.ID,
			Password:  tmp.Password.String,
			Privilege: tmp.Privilege.Int32,
		}

	} else if req.Name != nil {
		tmp, err := s.queries.GetUserAuthByName(ctx, *req.Name)
		if err != nil {
			return "", err
		}

		loginDetails = LoginDTO{
			ID:        tmp.ID,
			Password:  tmp.Password.String,
			Privilege: tmp.Privilege.Int32,
		}

	} else if req.Email != nil {
		tmp, err := s.queries.GetUserAuthByEmail(ctx, util.ToPgText(req.Email))
		if err != nil {
			return "", err
		}

		loginDetails = LoginDTO{
			ID:        tmp.ID,
			Password:  tmp.Password.String,
			Privilege: tmp.Privilege.Int32,
		}

	} else if req.Phone != nil {
		tmp, err := s.queries.GetUserAuthByPhone(ctx, util.ToPgText(req.Phone))
		if err != nil {
			return "", err
		}

		loginDetails = LoginDTO{
			ID:        tmp.ID,
			Password:  tmp.Password.String,
			Privilege: tmp.Privilege.Int32,
		}

	} else {
		return "", errors.New("Missing Identifer.")
	}

	if !util.VerifyPassword(loginDetails.Password, req.Password) {
		return "", errors.New("Invalid Credentials.")
	}

	return s.GenerateToken(loginDetails.ID, loginDetails.Privilege)
}
