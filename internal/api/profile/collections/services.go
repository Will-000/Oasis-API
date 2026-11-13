package collections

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

// User to Collection Service
func (s *Service) Create(ctx context.Context, params CollectionStateParameters, claims auth.ProfileClaims) (*CollectionState, error) {
	if !(params.ProfileID.Valid || params.CollectionID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.ProfileID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.CreateProfileCollectionStateBasic(ctx, postgres_db.CreateProfileCollectionStateBasicParams{
		ProfileID:    params.ProfileID.Int32,
		CollectionID: params.CollectionID.Int32,
		Viewed:       params.Viewed,
		Progress:     params.Progress,
		Like:         params.Like,
		Dislike:      params.Dislike,
		Favorite:     params.Favorite,
		Metadata:     params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	state := ToCollectionState(&rst)
	return &state, nil
}

func (s *Service) Get(ctx context.Context, params CollectionStateParameters, claims auth.ProfileClaims) (*CollectionState, error) {
	if !(params.ProfileID.Valid || params.CollectionID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	rst, err := s.queries.GetProfileCollectionState(ctx, postgres_db.GetProfileCollectionStateParams{
		ProfileID:    params.ProfileID.Int32,
		CollectionID: params.CollectionID.Int32,
	})
	if err != nil {
		return nil, err
	}

	if !rst.Public && (rst.ProfileID != claims.ProfileID || rst.Permission > s.cm.GetPemissions().ViewPermission) {
		return nil, errors.New("Unauthorized")
	}

	state := ToCollectionState(&rst)
	return &state, nil
}

func (s *Service) Upsert(ctx context.Context, params CollectionStateParameters, claims auth.ProfileClaims) (*CollectionState, error) {
	if !(params.ProfileID.Valid || params.CollectionID.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.ProfileID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpsertProfileCollectionState(ctx, postgres_db.UpsertProfileCollectionStateParams{
		ProfileID:    params.ProfileID.Int32,
		CollectionID: params.CollectionID.Int32,
		Viewed:       params.Viewed,
		Progress:     params.Progress,
		Like:         params.Like,
		Dislike:      params.Dislike,
		Favorite:     params.Favorite,
		Metadata:     params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	state := ToCollectionState(&rst)
	return &state, nil
}

func (s *Service) UpdatePermission(ctx context.Context, params CollectionStateParameters, claims auth.ProfileClaims) (*CollectionState, error) {
	if !(params.ProfileID.Valid || params.CollectionID.Valid || params.Permission.Valid) {
		return nil, errors.New("Missing profile_id and collection_id")
	}

	if params.ProfileID.Int32 != claims.ProfileID {
		return nil, errors.New("Unauthorized")
	}

	// Add check for permission

	rst, err := s.queries.UpdateProfileCollectionPermission(ctx, postgres_db.UpdateProfileCollectionPermissionParams{
		ProfileID:    params.ProfileID.Int32,
		CollectionID: params.CollectionID.Int32,
		Permission:   params.Permission,
	})
	if err != nil {
		return nil, err
	}

	state := ToCollectionState(&rst)
	return &state, nil
}

func (s *Service) Delete(ctx context.Context, params CollectionStateParameters, claims auth.ProfileClaims) error {
	if !(params.ProfileID.Valid || params.CollectionID.Valid || params.Permission.Valid) {
		return errors.New("Missing profile_id and collection_id")
	}

	if params.ProfileID.Int32 != claims.ProfileID {
		return errors.New("Unauthorized")
	}

	err := s.queries.DeleteProfileCollectionState(ctx, postgres_db.DeleteProfileCollectionStateParams{
		ProfileID:    params.ProfileID.Int32,
		CollectionID: params.CollectionID.Int32,
	})
	if err != nil {
		return err
	}

	return nil
}
