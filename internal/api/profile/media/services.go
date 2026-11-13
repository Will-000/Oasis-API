package media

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

// User to Media Services
func (s *Service) Create(ctx context.Context, params MediaStateParameters, claims auth.ProfileClaims) (*MediaState, error) {
	if !(params.ProfileID.Valid || params.MediaID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.ProfileID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.CreateProfileMediaStateBasic(ctx, postgres_db.CreateProfileMediaStateBasicParams{
		ProfileID: params.ProfileID.Int32,
		MediaID:   params.MediaID.Int32,
		Viewed:    params.Viewed,
		Progress:  params.Progress,
		Like:      params.Like,
		Dislike:   params.Dislike,
		Favorite:  params.Favorite,
		Metadata:  params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	state := ToMediaState(&rst)
	return &state, nil
}

func (s *Service) Get(ctx context.Context, params MediaStateParameters, claims auth.ProfileClaims) (*MediaState, error) {
	if !(params.ProfileID.Valid || params.MediaID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	rst, err := s.queries.GetProfileMediaState(ctx, postgres_db.GetProfileMediaStateParams{
		ProfileID: params.ProfileID.Int32,
		MediaID:   params.MediaID.Int32,
	})
	if err != nil {
		return nil, err
	}

	if !rst.Public && (rst.ProfileID != claims.ProfileID || rst.Permission > s.cm.GetPemissions().ViewPermission) {
		return nil, errors.New("Unauthorized")
	}

	state := ToMediaState(&rst)
	return &state, nil
}

func (s *Service) Upsert(ctx context.Context, params MediaStateParameters, claims auth.ProfileClaims) (*MediaState, error) {
	if !(params.ProfileID.Valid || params.MediaID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.ProfileID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpsertProfileMediaState(ctx, postgres_db.UpsertProfileMediaStateParams{
		ProfileID: params.ProfileID.Int32,
		MediaID:   params.MediaID.Int32,
		Viewed:    params.Viewed,
		Progress:  params.Progress,
		Like:      params.Like,
		Dislike:   params.Dislike,
		Favorite:  params.Favorite,
		Metadata:  params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	state := ToMediaState(&rst)
	return &state, nil
}

func (s *Service) UpdatePermission(ctx context.Context, params MediaStateParameters, claims auth.ProfileClaims) (*MediaState, error) {
	if !(params.ProfileID.Valid || params.MediaID.Valid || params.Permission.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.ProfileID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	// Add check for permission

	rst, err := s.queries.UpdateProfileMediaPermission(ctx, postgres_db.UpdateProfileMediaPermissionParams{
		ProfileID:  params.ProfileID.Int32,
		MediaID:    params.MediaID.Int32,
		Permission: params.Permission,
	})
	if err != nil {
		return nil, err
	}

	state := ToMediaState(&rst)
	return &state, nil
}

func (s *Service) Delete(ctx context.Context, params MediaStateParameters, claims auth.ProfileClaims) error {
	if !(params.ProfileID.Valid || params.MediaID.Valid || params.Permission.Valid) {
		return errors.New("Missing profile_id and collection_id")
	}

	if params.ProfileID.Int32 != claims.ProfileID {
		return errors.New("Unauthorized")
	}

	err := s.queries.DeleteProfileMediaState(ctx, postgres_db.DeleteProfileMediaStateParams{
		ProfileID: params.ProfileID.Int32,
		MediaID:   params.MediaID.Int32,
	})
	if err != nil {
		return err
	}

	return nil
}
