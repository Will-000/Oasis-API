package role

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	queries *postgres_db.Queries
}

func NewService(q *postgres_db.Queries) *Service {
	return &Service{queries: q}
}

// Role Services

// Public Routes
func (s *Service) Get(ctx context.Context, id int32) (*PublicRole, error) {
	rst, err := s.queries.GetRole(ctx, id)
	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) ListFiltered(ctx context.Context, params ListFilteredParams) (*[]PublicRole, error) {
	limit := int32(20)
	if params.Limit != nil && *params.Limit > 0 {
		limit = *params.Limit
		if limit > 100 {
			limit = 100
		}
	}

	offset := int32(0)
	if params.Offset != nil && *params.Offset >= 0 {
		offset = *params.Offset
	}

	filterParams := struct {
		Limit        int32
		Offset       int32
		Name         pgtype.Text
		IDMin        pgtype.Int4
		IDMax        pgtype.Int4
		PrivilegeMin pgtype.Int4
		PrivilegeMax pgtype.Int4
		CreatedMin   pgtype.Timestamptz
		CreatedMax   pgtype.Timestamptz
		ModifiedMin  pgtype.Timestamptz
		ModifiedMax  pgtype.Timestamptz
	}{
		Limit:        limit,
		Offset:       offset,
		Name:         util.ToPgText(params.Query),
		IDMin:        util.ToPgInt4(params.MinID),
		IDMax:        util.ToPgInt4(params.MaxID),
		PrivilegeMin: util.ToPgInt4(params.MinPrivilege),
		PrivilegeMax: util.ToPgInt4(params.MaxPrivilege),
		CreatedMin:   util.ToPgTimestamptz(params.MinCreated),
		CreatedMax:   util.ToPgTimestamptz(params.MaxCreated),
		ModifiedMin:  util.ToPgTimestamptz(params.MinModified),
		ModifiedMax:  util.ToPgTimestamptz(params.MaxModified),
	}

	var rsts []postgres_db.Role
	var err error

	sort := util.SortString(params.Sort)

	switch sort {
	case util.SortTuple{Field: "id", Direction: "asc"}:
		rsts, err = s.queries.ListRolesIDASC(ctx, postgres_db.ListRolesIDASCParams(filterParams))

	case util.SortTuple{Field: "id", Direction: "desc"}:
		rsts, err = s.queries.ListRolesIDDESC(ctx, postgres_db.ListRolesIDDESCParams(filterParams))

	case util.SortTuple{Field: "name", Direction: "asc"}:
		rsts, err = s.queries.ListRolesNameASC(ctx, postgres_db.ListRolesNameASCParams(filterParams))

	case util.SortTuple{Field: "name", Direction: "desc"}:
		rsts, err = s.queries.ListRolesNameDESC(ctx, postgres_db.ListRolesNameDESCParams(filterParams))

	case util.SortTuple{Field: "privilege", Direction: "asc"}:
		rsts, err = s.queries.ListRolesPrivilegeASC(ctx, postgres_db.ListRolesPrivilegeASCParams(filterParams))

	case util.SortTuple{Field: "privilege", Direction: "desc"}:
		rsts, err = s.queries.ListRolesPrivilegeDESC(ctx, postgres_db.ListRolesPrivilegeDESCParams(filterParams))

	case util.SortTuple{Field: "created", Direction: "asc"}:
		rsts, err = s.queries.ListRolesCreatedASC(ctx, postgres_db.ListRolesCreatedASCParams(filterParams))

	case util.SortTuple{Field: "created", Direction: "desc"}:
		rsts, err = s.queries.ListRolesCreatedDESC(ctx, postgres_db.ListRolesCreatedDESCParams(filterParams))

	case util.SortTuple{Field: "modified", Direction: "asc"}:
		rsts, err = s.queries.ListRolesModifiedASC(ctx, postgres_db.ListRolesModifiedASCParams(filterParams))

	case util.SortTuple{Field: "modified", Direction: "desc"}:
		rsts, err = s.queries.ListRolesModifiedDESC(ctx, postgres_db.ListRolesModifiedDESCParams(filterParams))

	default:
		rsts, err = s.queries.ListRolesIDASC(ctx, postgres_db.ListRolesIDASCParams(filterParams))
	}

	if err != nil {
		return nil, err
	}

	var users []PublicRole
	for _, rst := range rsts {
		users = append(users, ToPublicRole(&rst))
	}

	return &users, nil
}

// User Routes

// Moderator Routes
func (s *Service) Create(ctx context.Context, params CreateParams, requestPrivilege int32) (*PublicRole, error) {
	if params.Privilege == nil {
		*params.Privilege = 0
	}

	if *params.Privilege > requestPrivilege {
		return nil, errors.New("Unauthorized")
	}

	var rst postgres_db.Role
	var err error
	if params.Metadata != nil {
		rst, err = s.queries.CreateRole(ctx, postgres_db.CreateRoleParams{Name: params.Name, Metadata: params.Metadata})
	} else {
		rst, err = s.queries.CreateRoleBasic(ctx, params.Name)
	}

	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) Update(ctx context.Context, params UpdateParams, requestPrivilege int32) (*PublicRole, error) {
	role, err := s.queries.GetRole(ctx, params.ID)
	if role.Privilege > requestPrivilege {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateRole(ctx, postgres_db.UpdateRoleParams{Name: util.ToPgText(params.Name), Metadata: params.Metadata})
	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) UpdatePrivilege(ctx context.Context, params UpdatePrivilegeParams, requestPrivilege int32) (*PublicRole, error) {
	role, err := s.queries.GetRole(ctx, params.ID)
	if role.Privilege > requestPrivilege {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateRolePrivilege(ctx, postgres_db.UpdateRolePrivilegeParams{
		ID:        params.ID,
		Privilege: util.ToPgInt4(params.Privilege),
	})

	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) Delete(ctx context.Context, id int32, user_privilege int32) error {
	rst, err := s.queries.GetRole(ctx, id)
	if rst.Privilege > user_privilege {
		return errors.New("Unauthorized")
	}

	err = s.queries.DeleteRole(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

// Admin Routes
