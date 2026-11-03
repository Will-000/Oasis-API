package auth

import (
	"fmt"
)

type LoginProfile struct {
	ID        int32
	Username  string
	Handler   string
	RoleID    int32
	Privilege int32
	IsPrimary bool
}

type LoginResponse struct {
	RefreshToken       string         `json:"refresh_token"`
	Profiles           []LoginProfile `json:"profiles"`
	ActiveProfileToken string         `json:"active_profile_token,omitempty"`
}

type ProfileClaims struct {
	ProfileID int32 `json:"profile_id"`
	Privilege int32 `json:"privilege"`
}

func (p ProfileClaims) String() string {
	return fmt.Sprintf("ID: %s, Privilege: %d", p.ProfileID, p.Privilege)
}
