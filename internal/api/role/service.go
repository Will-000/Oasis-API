package role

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

// Role Services
func (s *Service) CreateRole(ctx context.Context, name string, metadata []byte) (*PublicRole, error) {
	var rst postgres_db.Role
	var err error
	if metadata != nil {
		rst, err = s.queries.CreateRole(ctx, postgres_db.CreateRoleParams{Name: name, Metadata: metadata})
	} else {
		rst, err = s.queries.CreateRoleBasic(ctx, name)
	}

	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) GetRole(ctx context.Context, id int32) (*PublicRole, error) {
	rst, err := s.queries.GetRole(ctx, id)
	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) GetRoles(ctx context.Context) (*[]PublicRole, error) {
	rsts, err := s.queries.ListRoles(ctx)
	if err != nil {
		return nil, err
	}

	var users []PublicRole
	for _, rst := range rsts {
		users = append(users, ToPublicRole(&rst))
	}

	return &users, nil
}

func (s *Service) UpdateRole(ctx context.Context, id int32, name string, metadata []byte) (*PublicRole, error) {
	rst, err := s.queries.UpdateRole(ctx, postgres_db.UpdateRoleParams{Name: util.ToPgText(&name), Metadata: metadata})
	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) DeleteRole(ctx context.Context, id int32) error {
	err := s.queries.DeleteRole(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
