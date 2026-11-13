package profile

import (
	"Oasis-Go/config"
	"Oasis-Go/internal/api/auth"
	"Oasis-Go/internal/postgres_db"
	"context"
	"errors"
)

type Service struct {
	queries *postgres_db.Queries
	cm      *config.ConfigManager
}

func NewService(q *postgres_db.Queries, cm *config.ConfigManager) *Service {
	return &Service{queries: q, cm: cm}
}

// Public
func (s *Service) Get(ctx context.Context, params ProfileParameters) (*Profile, error) {
	if !(params.ID.Valid) {
		return nil, errors.New("Missing id")
	}

	rst, err := s.queries.GetProfile(ctx, params.ID.Int32)
	if err != nil {
		return nil, err
	}

	profile := ToProfile(&rst)
	return &profile, nil
}

// Authenticated

// User
func (s *Service) Update(ctx context.Context, params ProfileParameters, claims auth.ProfileClaims) (*Profile, error) {
	if !(params.ID.Valid) {
		return nil, errors.New("Missing id")
	}

	if params.ID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateProfile(ctx, postgres_db.UpdateProfileParams{
		ID:             params.ID.Int32,
		Username:       params.Username,
		ProfilePicture: params.ProfilePicture,
		Bio:            params.Bio,
		Metadata:       params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	profile := ToProfile(&rst)
	return &profile, nil
}

func (s *Service) UpdateHandle(ctx context.Context, params ProfileParameters, claims auth.ProfileClaims) (*Profile, error) {
	if !(params.ID.Valid) {
		return nil, errors.New("Missing id")
	}

	if params.ID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateProfileHandle(ctx,
		postgres_db.UpdateProfileHandleParams{
			ID:     params.RoleID.Int32,
			Handle: params.Handle,
		},
	)
	if err != nil {
		return nil, err
	}

	profile := ToProfile(&rst)
	return &profile, nil
}

func (s *Service) Deactivate(ctx context.Context, params ProfileParameters, claims auth.ProfileClaims) error {
	if !(params.ID.Valid) {
		return errors.New("Missing id")
	}

	if params.ID.Int32 != claims.ProfileID || claims.Privilege >= s.cm.GetPrivileges().ModeratorPrivilege {
		return errors.New("Unauthorized")
	}

	err := s.queries.DeactivateProfile(ctx, params.ID.Int32)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, params ProfileParameters, claims auth.ProfileClaims) error {
	if !(params.ID.Valid) {
		return errors.New("Missing id")
	}

	if params.ID.Int32 != claims.ProfileID || claims.Privilege >= s.cm.GetPrivileges().ModeratorPrivilege {
		return errors.New("Unauthorized")
	}

	err := s.queries.DeleteProfile(ctx, params.ID.Int32)
	if err != nil {
		return err
	}

	return err
}

func (s *Service) RecoverUser(ctx context.Context, params ProfileParameters, claims auth.ProfileClaims) (*Profile, error) {
	if !(params.ID.Valid) {
		return nil, errors.New("Missing id")
	}

	if params.ID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, error := s.queries.RecoverProfile(ctx, params.ID.Int32)
	if error != nil {
		return nil, error
	}

	profile := ToProfile(&rst)
	return &profile, nil
}

// Moderator

// Admin
func (s *Service) UpdateRole(ctx context.Context, params ProfileParameters, claims auth.ProfileClaims) (*Profile, error) {
	if !(params.ID.Valid && params.RoleID.Valid) {
		return nil, errors.New("Missing id")
	}

	if params.ID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	role, err := s.queries.GetRole(ctx, params.RoleID.Int32)
	if err != nil {
		return nil, err
	}

	if role.Privilege > claims.Privilege && claims.Privilege < s.cm.GetPrivileges().AdminPrivilege {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateProfileRole(ctx,
		postgres_db.UpdateProfileRoleParams{
			ID:     params.ID.Int32,
			RoleID: params.RoleID,
		},
	)
	if err != nil {
		return nil, err
	}

	profile := ToProfile(&rst)
	return &profile, nil
}
