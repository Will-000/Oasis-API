package util

import (
	"Oasis-Go/internal/config"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type PaginatedRequest struct {
	Limit         *int32  `json:"limit"`
	Offset        *int32  `json:"offset"`
	SortField     *string `json:"sort_field"`
	SortDirection *string `json:"sort_direction"`
	Query         *string `json:"query"`
}

type PaginatedParameters struct {
	Limit         int32       `json:"limit"`
	Offset        int32       `json:"offset"`
	SortField     string      `json:"sort_field"`
	SortDirection string      `json:"sort_direction"`
	Query         pgtype.Text `json:"query"`
}

func ToPaginatedParameters(req *PaginatedRequest, def config.QueryValues) PaginatedParameters {
	var limit, offset int32 = def.Limit, def.Offset
	var field, direction string = def.Field, def.Direction

	if req.Limit != nil && *req.Limit > 0 {
		limit = *req.Limit

		if limit > def.MaxLimit {
			limit = def.MaxLimit
		}
	}

	if req.Offset != nil {
		offset = *req.Offset
	}

	if req.SortField != nil {
		field = *req.SortField
	}

	if req.SortDirection != nil {
		dir := strings.ToLower(*req.SortDirection)
		if dir == "asc" || dir == "desc" {
			direction = dir
		}
	}

	return PaginatedParameters{
		Limit:         limit,
		Offset:        offset,
		SortField:     field,
		SortDirection: direction,
		Query:         ToPgText(req.Query),
	}
}

type DateRangeRequest struct {
	MinCreated  *time.Time `json:"min_created"`
	MaxCreated  *time.Time `json:"max_created"`
	MinModified *time.Time `json:"min_modified"`
	MaxModified *time.Time `json:"max_modified"`
}

type DateRangeParameters struct {
	MinCreated  pgtype.Timestamptz `json:"min_created"`
	MaxCreated  pgtype.Timestamptz `json:"max_created"`
	MinModified pgtype.Timestamptz `json:"min_modified"`
	MaxModified pgtype.Timestamptz `json:"max_modified"`
}

func ToDateRangeParameters(req *DateRangeRequest) DateRangeParameters {
	return DateRangeParameters{
		MinCreated:  ToPgTimestamptz(req.MinCreated),
		MaxCreated:  ToPgTimestamptz(req.MaxCreated),
		MinModified: ToPgTimestamptz(req.MinModified),
		MaxModified: ToPgTimestamptz(req.MaxModified),
	}
}
