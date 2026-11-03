package media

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

// User to Media Services
func (s *Service) CreateUserMediaStateBasic(ctx context.Context, user_id, media_id int32) (*PublicUserMediaState, error) {
	rst, err := s.queries.CreateProfileMediaStateBasic(ctx, postgres_db.CreateProfileMediaStateBasicParams{
		ProfileID: user_id,
		MediaID:   media_id,
	})
	if err != nil {
		return nil, err
	}

	state := ToPublicUserMediaState(&rst)
	return &state, nil
}

func (s *Service) GetUserMediaState(ctx context.Context, user_id, media_id int32) (*PublicUserMediaState, error) {
	rst, err := s.queries.GetProfileMediaState(ctx, postgres_db.GetProfileMediaStateParams{
		ProfileID: user_id,
		MediaID:   media_id,
	})
	if err != nil {
		return nil, err
	}

	state := ToPublicUserMediaState(&rst)
	return &state, nil
}

func (s *Service) GetUsersMediaState(ctx context.Context, user_id int32) (*[]PublicUserMediaState, error) {
	rsts, err := s.queries.GetProfilesMediaState(ctx, user_id)
	if err != nil {
		return nil, err
	}
	var states []PublicUserMediaState
	for _, rst := range rsts {
		states = append(states, ToPublicUserMediaState(&rst))
	}
	return &states, nil
}

func (s *Service) UpsertUserMediaState(ctx context.Context, params UserMediaStateRequest) (*PublicUserMediaState, error) {
	rst, err := s.queries.UpsertProfileMediaState(ctx, postgres_db.UpsertProfileMediaStateParams{
		ProfileID: params.UserID,
		MediaID:   params.MediaID,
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

	state := ToPublicUserMediaState(&rst)
	return &state, nil
}

func (s *Service) UpdateUserMediaPermission(ctx context.Context, user_id, media_id int32, permission string) (*PublicUserMediaState, error) {
	rst, err := s.queries.UpdateProfileMediaPermission(ctx, postgres_db.UpdateProfileMediaPermissionParams{
		ProfileID:  user_id,
		MediaID:    media_id,
		Permission: util.ToPgText(&permission),
	})
	if err != nil {
		return nil, err
	}

	state := ToPublicUserMediaState(&rst)

	return &state, nil
}

func (s *Service) UpdateUserMediaOwned(ctx context.Context, user_id, media_id int32, owned bool) (*PublicUserMediaState, error) {
	rst, err := s.queries.UpdateProfileMediaOwned(ctx, postgres_db.UpdateProfileMediaOwnedParams{
		ProfileID: user_id,
		MediaID:   media_id,
		Owned:     util.ToPgBool(&owned),
	})
	if err != nil {
		return nil, err
	}

	state := ToPublicUserMediaState(&rst)

	return &state, nil
}

func (s *Service) DeleteUserMediaState(ctx context.Context, user_id, media_id int32) error {
	err := s.queries.DeleteProfileMediaState(ctx, postgres_db.DeleteProfileMediaStateParams{
		ProfileID: user_id,
		MediaID:   media_id,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) DeleteAllUserMediaStates(ctx context.Context, user_id int32) error {
	err := s.queries.DeleteAllProfileMediaStates(ctx, user_id)
	if err != nil {
		return err
	}

	return nil
}
