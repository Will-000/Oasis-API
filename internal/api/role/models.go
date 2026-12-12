package role

import (
	"Oasis-Go/internal/config"
	"Oasis-Go/internal/oasis_db"
	"Oasis-Go/internal/util"
	"encoding/json"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Role struct {
	ID        int32           `json:"id"`
	Name      string          `json:"name"`
	Privilege int32           `json:"privilege"`
	Created   time.Time       `json:"created"`
	Modified  time.Time       `json:"modified"`
	Metadata  json.RawMessage `json:"metadata"`
}

func ToRole(dbm *oasis_db.Role) Role {
	return Role{
		ID:        dbm.ID,
		Name:      dbm.Name,
		Privilege: dbm.Privilege,
		Created:   dbm.Created.Time,
		Modified:  dbm.Modified.Time,
		Metadata:  dbm.Metadata,
	}
}

type RoleRequest struct {
	ID        *int32          `json:"id"`
	Name      *string         `json:"name"`
	Privilege *int32          `json:"privilege"`
	Created   *time.Time      `json:"created"`
	Modified  *time.Time      `json:"modified"`
	Metadata  json.RawMessage `json:"metadata"`
}

type RoleParameters struct {
	ID        pgtype.Int4        `json:"id"`
	Name      pgtype.Text        `json:"name"`
	Privilege pgtype.Int4        `json:"privilege"`
	Created   pgtype.Timestamptz `json:"created"`
	Modified  pgtype.Timestamptz `json:"modified"`
	Metadata  json.RawMessage    `json:"metadata"`
}

func ToRoleParameters(req *RoleRequest) RoleParameters {
	return RoleParameters{
		ID:        util.ToPgInt4(req.ID),
		Name:      util.ToPgText(req.Name),
		Privilege: util.ToPgInt4(req.Privilege),
		Created:   util.ToPgTimestamptz(req.Created),
		Modified:  util.ToPgTimestamptz(req.Modified),
		Metadata:  req.Metadata,
	}
}

type RoleQueryRequest struct {
	util.PaginatedRequest
	util.DateRangeRequest

	MinID        *int32 `json:"min_id"`
	MaxID        *int32 `json:"max_id"`
	MinPrivilege *int32 `json:"min_privilege"`
	MaxPrivilege *int32 `json:"max_privilege"`
}

type RoleQueryParameters struct {
	util.PaginatedParameters
	util.DateRangeParameters

	MinID        pgtype.Int4 `json:"min_id"`
	MaxID        pgtype.Int4 `json:"max_id"`
	MinPrivilege pgtype.Int4 `json:"min_privilege"`
	MaxPrivilege pgtype.Int4 `json:"max_privilege"`
}

func ExtractRoleQueryRequest(q url.Values) (*RoleQueryRequest, error) {
	var req RoleQueryRequest
	var err error

	req.Limit, err = util.UrlToInt32(q, "limit")
	if err != nil {
		return nil, err
	}

	req.Offset, err = util.UrlToInt32(q, "offset")
	if err != nil {
		return nil, err
	}

	req.SortField = util.UrlToString(q, "sort_field")
	req.SortDirection = util.UrlToString(q, "sort_direction")
	req.Query = util.UrlToString(q, "query")

	req.MinID, err = util.UrlToInt32(q, "min_id")
	if err != nil {
		return nil, err
	}

	req.MaxID, err = util.UrlToInt32(q, "max_id")
	if err != nil {
		return nil, err
	}

	req.MinPrivilege, err = util.UrlToInt32(q, "min_privilege")
	if err != nil {
		return nil, err
	}

	req.MaxPrivilege, err = util.UrlToInt32(q, "max_privilege")
	if err != nil {
		return nil, err
	}

	req.MinCreated, err = util.UrlToTimestamptz(q, "min_created")
	if err != nil {
		return nil, err
	}

	req.MaxCreated, err = util.UrlToTimestamptz(q, "max_created")
	if err != nil {
		return nil, err
	}

	req.MinModified, err = util.UrlToTimestamptz(q, "min_modified")
	if err != nil {
		return nil, err
	}

	req.MaxModified, err = util.UrlToTimestamptz(q, "max_modified")
	if err != nil {
		return nil, err
	}

	return &req, nil
}

func ToRoleQueryParameters(req *RoleQueryRequest, def config.QueryValues) RoleQueryParameters {
	return RoleQueryParameters{
		PaginatedParameters: util.ToPaginatedParameters(&req.PaginatedRequest, def),
		DateRangeParameters: util.ToDateRangeParameters(&req.DateRangeRequest),

		MinID:        util.ToPgInt4(req.MinID),
		MaxID:        util.ToPgInt4(req.MaxID),
		MinPrivilege: util.ToPgInt4(req.MinPrivilege),
		MaxPrivilege: util.ToPgInt4(req.MaxPrivilege),
	}
}
