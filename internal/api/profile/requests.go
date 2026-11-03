package profile

import "encoding/json"

type CreateUserRequest struct {
	Username       string          `json:"username"`
	Handle         string          `json:"handle"`
	ProfilePicture *string         `json:"profile_picture"`
	Bio            *string         `json:"bio"`
	IsPrimary      *bool           `json:"is_primary"`
	Metadata       json.RawMessage `json:"metadata"`
}

type UpdateUserRequest struct {
	ID             int32           `json:"id"`
	Username       *string         `json:"username"`
	ProfilePicture *string         `json:"profile_picture"`
	Bio            *string         `json:"bio"`
	Metadata       json.RawMessage `json:"metadata"`
}
