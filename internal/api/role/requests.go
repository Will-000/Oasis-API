package role

import (
	"encoding/json"
	"time"
)

type ListFilteredParams struct {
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

type CreateParams struct {
	Name      string
	Privilege *int32
	Metadata  json.RawMessage
}

type UpdateParams struct {
	ID       int32
	Name     *string
	Metadata json.RawMessage
}

type UpdatePrivilegeParams struct {
	ID        int32
	Privilege *int32
}
