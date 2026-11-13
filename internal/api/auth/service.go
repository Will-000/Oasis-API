package auth

import (
	"Oasis-Go/config"
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

type Service struct {
	queries    *postgres_db.Queries
	jwtManager *JWTManager
	cm         *config.ConfigManager
}

func NewService(q *postgres_db.Queries, jwtSecret *JWTManager, cm *config.ConfigManager) *Service {
	return &Service{
		queries:    q,
		jwtManager: jwtSecret,
		cm:         cm,
	}
}

func (s *Service) GenerateToken() (rawToken string, hashToken string, err error) {
	b := make([]byte, 32)
	_, err = rand.Read(b)
	if err != nil {
		return "", "", err
	}

	rawToken = base64.RawURLEncoding.EncodeToString(b)

	hashBytes := sha256.Sum256([]byte(rawToken))
	hashToken = hex.EncodeToString(hashBytes[:])

	return rawToken, hashToken, nil
}

func (s *Service) GenerateProfileToken(claims ProfileClaims) (string, error) {
	return s.jwtManager.SignProfileToken(claims)
}

func (s *Service) Login(ctx context.Context, req LoginRequest, existingRawToken string) (*LoginResponse, error) {
	var loginDetails struct {
		ID       int32
		Password string
	}

	if req.Password == "" {
		return nil, errors.New("Missing Password.")
	}

	if req.Email != nil {
		tmp, err := s.queries.GetAuthByEmail(ctx, util.ToPgText(req.Email))
		if err != nil {
			return nil, errors.New("Invalid Credentials.")
		}

		loginDetails.ID = tmp.ID
		loginDetails.Password = tmp.Password.String

	} else if req.Phone != nil {
		tmp, err := s.queries.GetAuthByPhone(ctx, util.ToPgText(req.Phone))
		if err != nil {
			return nil, errors.New("Invalid Credentials.")
		}

		loginDetails.ID = tmp.ID
		loginDetails.Password = tmp.Password.String

	} else {
		return nil, errors.New("Missing Identifer.")
	}

	if !util.VerifyPassword(loginDetails.Password, req.Password) {
		return nil, errors.New("Invalid Credentials.")
	}

	rawToken, hashToken, err := s.GenerateToken()
	if err != nil {
		return nil, err
	}

	expires := time.Now().Add(s.cm.GetTokens().RefreshToken.Duration)

	sessionUpdated := false
	if existingRawToken != "" {
		oldHashBytes := sha256.Sum256([]byte(existingRawToken))
		oldHashToken := hex.EncodeToString(oldHashBytes[:])

		err := s.queries.UpdateExistingSession(ctx, postgres_db.UpdateExistingSessionParams{
			HashToken:   hashToken,
			Expires:     util.ToPgTimestamptz(&expires),
			UserAgent:   util.ToPgText(&req.UserAgent),
			HashToken_2: oldHashToken,
		})
		if err == nil {
			sessionUpdated = true
		}
	}

	if !sessionUpdated {
		err = s.queries.CreateSession(ctx, postgres_db.CreateSessionParams{
			AccountID: loginDetails.ID,
			HashToken: hashToken,
			UserAgent: util.ToPgText(&req.UserAgent),
			Expires:   util.ToPgTimestamptz(&expires),
		})
		if err != nil {
			return nil, err
		}
	}

	dbProfiles, err := s.queries.ListAuthProfiles(ctx, loginDetails.ID)
	if err != nil {
		return nil, err
	}

	var profiles []LoginProfile

	for _, profile := range dbProfiles {
		profiles = append(profiles, LoginProfile{
			ID:        profile.ID,
			Username:  profile.Username,
			Handler:   profile.Handle,
			RoleID:    profile.RoleID,
			Privilege: profile.Privilege,
			IsPrimary: profile.IsPrimary,
		})
	}

	response := LoginResponse{
		RefreshToken: rawToken,
		Profiles:     profiles,
	}

	if req.ProfileID != nil && *req.ProfileID != 0 {
		for _, profile := range profiles {
			if profile.ID == *req.ProfileID {
				token, err := s.GenerateProfileToken(ProfileClaims{
					ProfileID: profile.ID,
					Privilege: profile.Privilege,
				})
				if err != nil {
					return nil, err
				}

				response.ActiveProfileToken = token
			}
		}

		if response.ActiveProfileToken == "" {
			return nil, errors.New("Not a valid profile id.")
		}
	} else if len(profiles) == 1 {
		token, err := s.GenerateProfileToken(ProfileClaims{
			ProfileID: profiles[0].ID,
			Privilege: profiles[0].Privilege,
		})
		if err != nil {
			return nil, err
		}

		response.ActiveProfileToken = token
	}

	return &response, nil
}

func (s *Service) RefreshToken(ctx context.Context, refreshToken string, profileToken ProfileClaims) (string, error) {
	hashBytes := sha256.Sum256([]byte(refreshToken))
	hashToken := hex.EncodeToString(hashBytes[:])

	session, err := s.queries.GetSessionByHash(ctx, hashToken)
	if err != nil {
		return "", errors.New("invalid session")
	}

	profile, err := s.queries.GetAuthProfile(ctx, postgres_db.GetAuthProfileParams{
		ID:        profileToken.ProfileID,
		AccountID: session.AccountID,
	})
	if err != nil {
		return "", errors.New("profile not found")
	}

	newToken, err := s.GenerateProfileToken(ProfileClaims{
		ProfileID: profile.ID,
		Privilege: profile.Privilege,
	})
	if err != nil {
		return "", err
	}

	return newToken, nil
}
