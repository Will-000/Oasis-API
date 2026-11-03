package relationships

import (
	"Oasis-Go/internal/postgres_db"
	"context"
)

type Service struct {
	queries *postgres_db.Queries
}

func NewService(q *postgres_db.Queries) *Service {
	return &Service{queries: q}
}

// User to User Services
func (s *Service) CreateUserConnection(ctx context.Context, params UserConnectionRequest) (*PublicUserConnection, error) {
	rst, error := s.queries.CreateProfileConnection(ctx, postgres_db.CreateProfileConnectionParams{
		SendProfile:    params.AID,
		ReceiveProfile: params.BID,
		Type:           *params.Type,
		Metadata:       params.Metadata,
	})
	if error != nil {
		return nil, error
	}

	user := ToPublicUserConnection(&rst)

	return &user, nil
}

func (s *Service) GetUserAConnections(ctx context.Context, a_id int32) (*[]PublicUserConnection, error) {
	rsts, error := s.queries.GetProfileAConnections(ctx, a_id)
	if error != nil {
		return nil, error
	}

	var users []PublicUserConnection
	for _, rst := range rsts {
		users = append(users, ToPublicUserConnection(&rst))
	}

	return &users, nil
}

func (s *Service) GetUserBConnections(ctx context.Context, b_id int32) (*[]PublicUserConnection, error) {
	rsts, error := s.queries.GetProfileBConnections(ctx, b_id)
	if error != nil {
		return nil, error
	}

	var users []PublicUserConnection
	for _, rst := range rsts {
		users = append(users, ToPublicUserConnection(&rst))
	}

	return &users, nil
}

func (s *Service) GetUserAConnectionsType(ctx context.Context, a_id int32, type_ string) (*[]PublicUserConnection, error) {
	rsts, error := s.queries.GetProfileAConnectionsByType(ctx,
		postgres_db.GetProfileAConnectionsByTypeParams{
			SendProfile: a_id,
			Type:        type_,
		},
	)
	if error != nil {
		return nil, error
	}

	var users []PublicUserConnection
	for _, rst := range rsts {
		users = append(users, ToPublicUserConnection(&rst))
	}

	return &users, nil
}

func (s *Service) GetUserBConnectionsType(ctx context.Context, b_id int32, type_ string) (*[]PublicUserConnection, error) {
	rsts, error := s.queries.GetProfileBConnectionsByType(ctx,
		postgres_db.GetProfileBConnectionsByTypeParams{
			ReceiveProfile: b_id,
			Type:           type_,
		},
	)
	if error != nil {
		return nil, error
	}

	var users []PublicUserConnection
	for _, rst := range rsts {
		users = append(users, ToPublicUserConnection(&rst))
	}

	return &users, nil
}

func (s *Service) GetUsersConnection(ctx context.Context, a_id int32, b_id int32) (*PublicUserConnection, error) {
	rst, error := s.queries.GetProfilesConnection(ctx,
		postgres_db.GetProfilesConnectionParams{
			SendProfile:    a_id,
			ReceiveProfile: b_id,
		},
	)
	if error != nil {
		return nil, error
	}

	user := ToPublicUserConnection(&rst)

	return &user, nil
}

func (s *Service) UpdateUserConnection(ctx context.Context, params UserConnectionRequest) (*PublicUserConnection, error) {
	rst, error := s.queries.UpdateProfileConnection(ctx, postgres_db.UpdateProfileConnectionParams{
		SendProfile:    params.AID,
		ReceiveProfile: params.BID,
		Type:           *params.Type,
		Metadata:       params.Metadata,
	})
	if error != nil {
		return nil, error
	}

	user := ToPublicUserConnection(&rst)

	return &user, nil
}

func (s *Service) DeleteUserConnetion(ctx context.Context, a_id int32, b_id int32) error {
	error := s.queries.DeleteProfilesConnection(ctx,
		postgres_db.DeleteProfilesConnectionParams{
			SendProfile:    a_id,
			ReceiveProfile: b_id,
		},
	)

	if error != nil {
		return error
	}

	return nil
}
