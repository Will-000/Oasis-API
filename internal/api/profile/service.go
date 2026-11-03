package profile

import (
	"Oasis-Go/internal/api/auth"
	"Oasis-Go/internal/config"
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
	"errors"
)

type Service struct {
	queries *postgres_db.Queries
}

func NewService(q *postgres_db.Queries) *Service {
	return &Service{queries: q}
}

// Public
func (s *Service) Get(ctx context.Context, id int32) (*PublicUserProfile, error) {
	rst, err := s.queries.GetProfile(ctx, id)
	if err != nil {
		return nil, err
	}

	profile := PublicUserProfile{
		ID:             rst.ID,
		Username:       rst.Username,
		Handle:         rst.Handle,
		Created:        rst.Created.Time,
		Modified:       rst.Modified.Time,
		ProfilePicture: &rst.ProfilePicture.String,
		Bio:            &rst.Bio.String,
		RoleID:         rst.RoleID,
		Metadata:       rst.Metadata,
	}

	return &profile, nil
}

// Authenticated
func (s *Service) Create(ctx context.Context, params CreateUserRequest, claims auth.ProfileClaims) (*PublicUserProfile, error) {
	rst, err := s.queries.CreateProfile(ctx, postgres_db.CreateProfileParams{
		AccountID:      claims.ProfileID,
		Username:       params.Username,
		Handle:         params.Handle,
		ProfilePicture: util.ToPgText(params.ProfilePicture),
		Privilege:      config.PrivilegeUser,
		Bio:            util.ToPgText(params.Bio),
		IsPrimary:      util.ToPgBool(params.IsPrimary),
		Metadata:       params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	profile := PublicUserProfile{
		ID:             rst.ID,
		Username:       rst.Username,
		Handle:         rst.Handle,
		Created:        rst.Created.Time,
		Modified:       rst.Modified.Time,
		ProfilePicture: &rst.ProfilePicture.String,
		Bio:            &rst.Bio.String,
		RoleID:         rst.RoleID,
		Metadata:       rst.Metadata,
	}

	return &profile, nil
}

// User
func (s *Service) Update(ctx context.Context, params UpdateUserRequest, claims auth.ProfileClaims) (*PublicUserProfile, error) {
	if params.ID != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateProfile(ctx, postgres_db.UpdateProfileParams{
		ID:             params.ID,
		Username:       util.ToPgText(params.Username),
		ProfilePicture: util.ToPgText(params.ProfilePicture),
		Bio:            util.ToPgText(params.Bio),
		Metadata:       params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	profile := PublicUserProfile{
		ID:             rst.ID,
		Username:       rst.Username,
		Handle:         rst.Handle,
		Created:        rst.Created.Time,
		Modified:       rst.Modified.Time,
		ProfilePicture: &rst.ProfilePicture.String,
		Bio:            &rst.Bio.String,
		RoleID:         rst.RoleID,
		Metadata:       rst.Metadata,
	}

	return &profile, nil
}

func (s *Service) UpdateHandle(ctx context.Context, id int32, handle string, claims auth.ProfileClaims) (*PublicUserProfile, error) {
	if id != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateProfileHandle(ctx,
		postgres_db.UpdateProfileHandleParams{ID: id, Handle: util.ToPgText(&handle)},
	)

	if err != nil {
		return nil, err
	}

	profile := PublicUserProfile{
		ID:             rst.ID,
		Username:       rst.Username,
		Handle:         rst.Handle,
		Created:        rst.Created.Time,
		Modified:       rst.Modified.Time,
		ProfilePicture: &rst.ProfilePicture.String,
		Bio:            &rst.Bio.String,
		RoleID:         rst.RoleID,
		Metadata:       rst.Metadata,
	}

	return &profile, nil
}

func (s *Service) Deactivate(ctx context.Context, id int32, claims auth.ProfileClaims) error {
	if id != claims.ProfileID || claims.Privilege >= config.PrivilegeModerator {
		return errors.New("Unauthorized")
	}

	err := s.queries.DeactivateProfile(ctx, id)

	if err != nil {
		return err
	}

	return err
}

func (s *Service) Delete(ctx context.Context, id int32, claims auth.ProfileClaims) error {
	if id != claims.ProfileID || claims.Privilege >= config.PrivilegeModerator {
		return errors.New("Unauthorized")
	}

	err := s.queries.DeleteProfile(ctx, id)

	if err != nil {
		return err
	}

	return err
}

func (s *Service) RecoverUser(ctx context.Context, id int32, claims auth.ProfileClaims) (*PublicUserProfile, error) {
	if id != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, error := s.queries.RecoverProfile(ctx, id)

	if error != nil {
		return nil, error
	}

	profile := PublicUserProfile{
		ID:             rst.ID,
		Username:       rst.Username,
		Handle:         rst.Handle,
		Created:        rst.Created.Time,
		Modified:       rst.Modified.Time,
		ProfilePicture: &rst.ProfilePicture.String,
		Bio:            &rst.Bio.String,
		RoleID:         rst.RoleID,
		Metadata:       rst.Metadata,
	}

	return &profile, nil
}

// Moderator

// Admin
func (s *Service) UpdateRole(ctx context.Context, id int32, role_id int32, claims auth.ProfileClaims) (*PublicUserProfile, error) {
	role, err := s.queries.GetRole(ctx, role_id)
	if err != nil {
		return nil, err
	}

	if role.Privilege > claims.Privilege && claims.Privilege < config.PrivilegeAdmin {
		return nil, errors.New("unauthorized")
	}

	rst, err := s.queries.UpdateProfileRole(ctx,
		postgres_db.UpdateProfileRoleParams{ID: id, RoleID: util.ToPgInt4(&role_id)},
	)
	if err != nil {
		return nil, err
	}

	profile := PublicUserProfile{
		ID:             rst.ID,
		Username:       rst.Username,
		Handle:         rst.Handle,
		Created:        rst.Created.Time,
		Modified:       rst.Modified.Time,
		ProfilePicture: &rst.ProfilePicture.String,
		Bio:            &rst.Bio.String,
		RoleID:         rst.RoleID,
		Metadata:       rst.Metadata,
	}

	return &profile, nil
}
