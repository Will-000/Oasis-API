package role

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	queries *postgres_db.Queries
}

func NewService(q *postgres_db.Queries) *Service {
	return &Service{queries: q}
}

// Request Data
type ListParams struct {
	Limit        *int32     `json:"limit"`
	Offset       *int32     `json:"offset"`
	Sort         *string    `json:"sort"`
	Query        *string    `json:"query"`
	MinID        *int32     `json:"min_id"`
	MaxID        *int32     `json:"max_id"`
	MinPrivilege *int32     `json:"min_privilege"`
	MaxPrivilege *int32     `json:"max_privilege"`
	MinCreated   *time.Time `json:"min_created"`
	MaxCreated   *time.Time `json:"max_created"`
	MinModified  *time.Time `json:"min_modified"`
	MaxModified  *time.Time `json:"max_modified"`
}

// Role Services

// Public Routes
func (s *Service) GetRole(ctx context.Context, id int32) (*PublicRole, error) {
	rst, err := s.queries.GetRole(ctx, id)
	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) ListFilteredRoles(ctx context.Context, params ListParams) (*[]PublicRole, error) {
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
func (s *Service) CreateRole(ctx context.Context, name string, privilege int32, metadata []byte, user_privilege int32) (*PublicRole, error) {
	if privilege > user_privilege {
		return nil, errors.New("Unauthorized")
	}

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

func (s *Service) UpdateRole(ctx context.Context, id int32, name string, metadata []byte, user_privilege int32) (*PublicRole, error) {
	rst, err := s.queries.GetRole(ctx, id)
	if rst.Privilege.Int32 > user_privilege {
		return nil, errors.New("Unauthorized")
	}

	rst, err = s.queries.UpdateRole(ctx, postgres_db.UpdateRoleParams{Name: util.ToPgText(&name), Metadata: metadata})
	if err != nil {
		return nil, err
	}

	user := ToPublicRole(&rst)

	return &user, nil
}

func (s *Service) DeleteRole(ctx context.Context, id int32, user_privilege int32) error {
	rst, err := s.queries.GetRole(ctx, id)
	if rst.Privilege.Int32 > user_privilege {
		return errors.New("Unauthorized")
	}

	err = s.queries.DeleteRole(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

// Admin Routes
