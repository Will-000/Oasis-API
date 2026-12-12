package role

import (
	"Oasis-Go/internal/api/auth"
	"Oasis-Go/internal/config"
	"Oasis-Go/internal/oasis_db"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	queries *oasis_db.Queries
	cm      *config.ConfigManager
}

func NewService(q *oasis_db.Queries, cm *config.ConfigManager) *Service {
	return &Service{queries: q, cm: cm}
}

// Role Services

// Public Routes
func (s *Service) Get(ctx context.Context, params RoleParameters) (*Role, error) {
	if !(params.ID.Valid) {
		return nil, errors.New("Missing id")
	}

	rst, err := s.queries.GetRole(ctx, params.ID.Int32)
	if err != nil {
		return nil, err
	}

	role := ToRole(&rst)
	return &role, nil
}

func (s *Service) ListFiltered(ctx context.Context, params RoleQueryParameters) (*[]Role, error) {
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
		Limit:        params.Limit,
		Offset:       params.Offset,
		Name:         params.Query,
		IDMin:        params.MinID,
		IDMax:        params.MaxID,
		PrivilegeMin: params.MinPrivilege,
		PrivilegeMax: params.MaxPrivilege,
		CreatedMin:   params.MinCreated,
		CreatedMax:   params.MaxCreated,
		ModifiedMin:  params.MinCreated,
		ModifiedMax:  params.MaxModified,
	}

	var rsts []oasis_db.Role
	var err error

	type Sort struct {
		Field     string
		Direction string
	}

	sort := Sort{
		Field:     params.SortField,
		Direction: params.SortDirection,
	}

	switch sort {
	case Sort{Field: "id", Direction: "asc"}:
		rsts, err = s.queries.ListRolesIDASC(ctx, oasis_db.ListRolesIDASCParams(filterParams))

	case Sort{Field: "id", Direction: "desc"}:
		rsts, err = s.queries.ListRolesIDDESC(ctx, oasis_db.ListRolesIDDESCParams(filterParams))

	case Sort{Field: "name", Direction: "asc"}:
		rsts, err = s.queries.ListRolesNameASC(ctx, oasis_db.ListRolesNameASCParams(filterParams))

	case Sort{Field: "name", Direction: "desc"}:
		rsts, err = s.queries.ListRolesNameDESC(ctx, oasis_db.ListRolesNameDESCParams(filterParams))

	case Sort{Field: "privilege", Direction: "asc"}:
		rsts, err = s.queries.ListRolesPrivilegeASC(ctx, oasis_db.ListRolesPrivilegeASCParams(filterParams))

	case Sort{Field: "privilege", Direction: "desc"}:
		rsts, err = s.queries.ListRolesPrivilegeDESC(ctx, oasis_db.ListRolesPrivilegeDESCParams(filterParams))

	case Sort{Field: "created", Direction: "asc"}:
		rsts, err = s.queries.ListRolesCreatedASC(ctx, oasis_db.ListRolesCreatedASCParams(filterParams))

	case Sort{Field: "created", Direction: "desc"}:
		rsts, err = s.queries.ListRolesCreatedDESC(ctx, oasis_db.ListRolesCreatedDESCParams(filterParams))

	case Sort{Field: "modified", Direction: "asc"}:
		rsts, err = s.queries.ListRolesModifiedASC(ctx, oasis_db.ListRolesModifiedASCParams(filterParams))

	case Sort{Field: "modified", Direction: "desc"}:
		rsts, err = s.queries.ListRolesModifiedDESC(ctx, oasis_db.ListRolesModifiedDESCParams(filterParams))

	default:
		rsts, err = s.queries.ListRolesIDASC(ctx, oasis_db.ListRolesIDASCParams(filterParams))
	}
	if err != nil {
		return nil, err
	}

	var roles []Role
	for _, rst := range rsts {
		roles = append(roles, ToRole(&rst))
	}

	return &roles, nil
}

// User Routes

// Moderator Routes
func (s *Service) Create(ctx context.Context, params RoleParameters, claims auth.ProfileClaims) (*Role, error) {
	if !(params.Name.Valid && params.Privilege.Valid) {
		return nil, errors.New("Unauthorized")
	}

	if params.Privilege.Int32 > claims.Privilege && s.cm.GetPrivileges().AdminPrivilege > claims.Privilege {
		return nil, errors.New("Unauthorized")
	}

	var rst oasis_db.Role
	var err error

	if params.Metadata != nil {
		rst, err = s.queries.CreateRole(ctx, oasis_db.CreateRoleParams{
			Name:      params.Name.String,
			Privilege: params.Privilege,
			Metadata:  params.Metadata,
		})
	} else {
		rst, err = s.queries.CreateRoleBasic(ctx, oasis_db.CreateRoleBasicParams{
			Name:      params.Name.String,
			Privilege: params.Privilege,
		})
	}
	if err != nil {
		return nil, err
	}

	role := ToRole(&rst)
	return &role, nil
}

func (s *Service) Update(ctx context.Context, params RoleParameters, claims auth.ProfileClaims) (*Role, error) {
	if !(params.ID.Valid) {
		return nil, errors.New("Missing id")
	}

	if params.Privilege.Int32 > claims.Privilege && s.cm.GetPrivileges().AdminPrivilege > claims.Privilege {
		return nil, errors.New("Unauthorized")
	}

	tmp, err := s.queries.GetRole(ctx, params.ID.Int32)
	if tmp.Privilege > claims.Privilege && s.cm.GetPrivileges().AdminPrivilege > claims.Privilege {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateRole(ctx, oasis_db.UpdateRoleParams{
		Name:     params.Name,
		Metadata: params.Metadata,
	})
	if err != nil {
		return nil, err
	}

	role := ToRole(&rst)
	return &role, nil
}

func (s *Service) UpdatePrivilege(ctx context.Context, params RoleParameters, claims auth.ProfileClaims) (*Role, error) {
	if !(params.ID.Valid) {
		return nil, errors.New("Missing id")
	}

	if params.Privilege.Int32 > claims.Privilege && s.cm.GetPrivileges().AdminPrivilege > claims.Privilege {
		return nil, errors.New("Unauthorized")
	}

	tmp, err := s.queries.GetRole(ctx, params.ID.Int32)
	if tmp.Privilege > claims.Privilege && s.cm.GetPrivileges().AdminPrivilege > claims.Privilege {
		return nil, errors.New("Unauthorized")
	}

	rst, err := s.queries.UpdateRolePrivilege(ctx, oasis_db.UpdateRolePrivilegeParams{
		ID:        params.ID.Int32,
		Privilege: params.Privilege,
	})
	if err != nil {
		return nil, err
	}

	role := ToRole(&rst)
	return &role, nil
}

func (s *Service) Delete(ctx context.Context, params RoleParameters, claims auth.ProfileClaims) error {
	if !(params.ID.Valid) {
		return errors.New("Missing id")
	}

	if params.Privilege.Int32 > claims.Privilege && s.cm.GetPrivileges().AdminPrivilege > claims.Privilege {
		return errors.New("Unauthorized")
	}

	rst, err := s.queries.GetRole(ctx, params.ID.Int32)
	if rst.Privilege > claims.Privilege && s.cm.GetPrivileges().AdminPrivilege > claims.Privilege {
		return errors.New("Unauthorized")
	}

	err = s.queries.DeleteRole(ctx, params.ID.Int32)
	if err != nil {
		return err
	}

	return nil
}

// Admin Routes
