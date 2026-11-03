package profile

import (
	"encoding/json"
	"time"
)

type PublicUserProfile struct {
	ID             int32           `json:"id"`
	Username       string          `json:"username"`
	Handle         string          `json:"handle"`
	Created        time.Time       `json:"created"`
	Modified       time.Time       `json:"modified"`
	Deleted        *time.Time      `json:"deleted"`
	ProfilePicture *string         `json:"profile_picture"`
	Bio            *string         `json:"bio"`
	RoleID         int32           `json:"role_id"`
	Metadata       json.RawMessage `json:"metadata"`
}
