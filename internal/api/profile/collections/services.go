package collections

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
)

type Service struct {
	queries *postgres_db.Queries
}

func NewService(q *postgres_db.Queries) *Service {
	return &Service{queries: q}
}

// User to Collection Service
func (s *Service) CreateUserCollectionStateBasic(ctx context.Context, user_id, collection_id int32) (*PublicUserCollectionState, error) {
	rst, err := s.queries.CreateProfileCollectionStateBasic(ctx, postgres_db.CreateProfileCollectionStateBasicParams{
		ProfileID:    user_id,
		CollectionID: collection_id,
	})
	if err != nil {
		return nil, err
	}

	state := ToPublicCollectionState(&rst)
	return &state, nil
}

func (s *Service) GetUserCollectionState(ctx context.Context, user_id, collection_id int32) (*PublicUserCollectionState, error) {
	rst, err := s.queries.GetProfileCollectionState(ctx, postgres_db.GetProfileCollectionStateParams{
		ProfileID:    user_id,
		CollectionID: collection_id,
	})
	if err != nil {
		return nil, err
	}

	state := ToPublicCollectionState(&rst)
	return &state, nil
}

func (s *Service) GetUsersCollectionState(ctx context.Context, user_id int32) (*[]PublicUserCollectionState, error) {
	rsts, err := s.queries.GetProfilesCollectionState(ctx, user_id)
	if err != nil {
		return nil, err
	}
	var states []PublicUserCollectionState
	for _, rst := range rsts {
		states = append(states, ToPublicCollectionState(&rst))
	}
	return &states, nil
}

func (s *Service) UpsertUserCollectionState(ctx context.Context, params UserCollectionStateRequest) (*PublicUserCollectionState, error) {
	rst, err := s.queries.UpsertProfileCollectionState(ctx, postgres_db.UpsertProfileCollectionStateParams{
		ProfileID:    params.UserID,
		CollectionID: params.CollectionID,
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

	state := ToPublicCollectionState(&rst)
	return &state, nil
}

func (s *Service) UpdateUserCollectionPermission(ctx context.Context, user_id, collection_id int32, permission string) (*PublicUserCollectionState, error) {
	rst, err := s.queries.UpdateProfileCollectionPermission(ctx, postgres_db.UpdateProfileCollectionPermissionParams{
		ProfileID:    user_id,
		CollectionID: collection_id,
		Permission:   util.ToPgText(&permission),
	})
	if err != nil {
		return nil, err
	}

	state := ToPublicCollectionState(&rst)

	return &state, nil
}

func (s *Service) UpdateUserCollectionOwned(ctx context.Context, user_id, collection_id int32, owned bool) (*PublicUserCollectionState, error) {
	rst, err := s.queries.UpdateProfileCollectionOwned(ctx, postgres_db.UpdateProfileCollectionOwnedParams{
		ProfileID:    user_id,
		CollectionID: collection_id,
		Owned:        util.ToPgBool(&owned),
	})
	if err != nil {
		return nil, err
	}

	state := ToPublicCollectionState(&rst)

	return &state, nil
}

func (s *Service) DeleteUserCollectionState(ctx context.Context, user_id, collection_id int32) error {
	err := s.queries.DeleteProfileCollectionState(ctx, postgres_db.DeleteProfileCollectionStateParams{
		ProfileID:    user_id,
		CollectionID: collection_id,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) DeleteAllUserCollectionStates(ctx context.Context, user_id int32) error {
	err := s.queries.DeleteAllProfileCollectionStates(ctx, user_id)
	if err != nil {
		return err
	}

	return nil
}
