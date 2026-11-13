package profile

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Profile struct {
	ID             int32           `json:"id"`
	Username       string          `json:"username"`
	Handle         string          `json:"handle"`
	Created        time.Time       `json:"created"`
	Modified       time.Time       `json:"modified"`
	Deleted        *time.Time      `json:"deleted"`
	ProfilePicture string          `json:"profile_picture"`
	Bio            string          `json:"bio"`
	RoleID         int32           `json:"role_id"`
	Metadata       json.RawMessage `json:"metadata"`
}

type ProfileRequest struct {
	ID             *int32          `json:"id"`
	Username       *string         `json:"username"`
	Handle         *string         `json:"handle"`
	Created        *time.Time      `json:"created"`
	Modified       *time.Time      `json:"modified"`
	Deleted        *time.Time      `json:"deleted"`
	ProfilePicture *string         `json:"profile_picture"`
	Bio            *string         `json:"bio"`
	RoleID         *int32          `json:"role_id"`
	Metadata       json.RawMessage `json:"metadata"`
}

type ProfileParameters struct {
	ID             pgtype.Int4        `json:"id"`
	Username       pgtype.Text        `json:"username"`
	Handle         pgtype.Text        `json:"handle"`
	Created        pgtype.Timestamptz `json:"created"`
	Modified       pgtype.Timestamptz `json:"modified"`
	Deleted        pgtype.Timestamptz `json:"deleted"`
	ProfilePicture pgtype.Text        `json:"profile_picture"`
	Bio            pgtype.Text        `json:"bio"`
	RoleID         pgtype.Int4        `json:"role_id"`
	Metadata       json.RawMessage    `json:"metadata"`
}

func ToProfile(dmb *postgres_db.Profile) Profile {
	return Profile{
		ID:             dmb.ID,
		Username:       dmb.Username,
		Handle:         dmb.Handle,
		Created:        dmb.Created.Time,
		Modified:       dmb.Modified.Time,
		Deleted:        &dmb.Deleted.Time,
		ProfilePicture: dmb.ProfilePicture,
		Bio:            dmb.Bio,
		RoleID:         dmb.RoleID,
		Metadata:       dmb.Metadata,
	}
}

func ToProfileParameters(req *ProfileRequest) ProfileParameters {
	return ProfileParameters{
		ID:             util.ToPgInt4(req.ID),
		Username:       util.ToPgText(req.Username),
		Handle:         util.ToPgText(req.Handle),
		Created:        util.ToPgTimestamptz(req.Created),
		Modified:       util.ToPgTimestamptz(req.Modified),
		Deleted:        util.ToPgTimestamptz(req.Deleted),
		ProfilePicture: util.ToPgText(req.ProfilePicture),
		Bio:            util.ToPgText(req.Bio),
		RoleID:         util.ToPgInt4(req.RoleID),
		Metadata:       req.Metadata,
	}
}
