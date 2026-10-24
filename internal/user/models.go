package user

import (
	"Oasis-Go/internal/postgres_db"
	"encoding/json"
	"time"
)

type Permissions string

const (
	None  Permissions = "none"
	View  Permissions = "view"
	Edit  Permissions = "edit"
	Owner Permissions = "owner"
)

type PublicRole struct {
	ID       int32           `json:"id"`
	Name     string          `json:"name"`
	Created  time.Time       `json:"created"`
	Modified time.Time       `json:"modified"`
	Metadata json.RawMessage `json:"metadata"`
}

func ToPublicRole(dbm *postgres_db.Role) PublicRole {
	return PublicRole{
		ID:       dbm.ID,
		Name:     dbm.Name,
		Created:  dbm.Created.Time,
		Modified: dbm.Modified.Time,
		Metadata: dbm.Metadata,
	}
}

type PublicUserProfile struct {
	ID       int32           `json:"id"`
	Name     string          `json:"name"`
	Created  time.Time       `json:"created"`
	Modified time.Time       `json:"modified"`
	Deleted  *time.Time      `json:"deleted"`
	Profile  *string         `json:"profile"`
	Bio      *string         `json:"bio"`
	RoleID   *int32          `json:"role_id"`
	Metadata json.RawMessage `json:"metadata"`
}

type PrivateUserProfile struct {
	PublicUserProfile
	Email *string `json:"email"`
	Phone *string `json:"phone"`
}

type PublicUserConnection struct {
	AID      int32     `json:"a_id"`
	BID      int32     `json:"b_id"`
	Type     string    `json:"type"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
	Metadata []byte    `json:"metadata"`
}

func ToPublicUserConnection(dbm *postgres_db.UserUser) PublicUserConnection {
	return PublicUserConnection{
		AID:      dbm.UserAID,
		BID:      dbm.UserBID,
		Type:     dbm.Type,
		Created:  dbm.Created.Time,
		Modified: dbm.Modified.Time,
		Metadata: dbm.Metadata,
	}
}

type PublicUserMediaState struct {
	UserID     int32     `json:"user_id"`
	MediaID    int32     `json:"media_id"`
	Owned      *bool     `json:"owner"`
	Created    time.Time `json:"created"`
	Modified   time.Time `json:"modified"`
	Viewed     *int32    `json:"viewed"`
	Progress   *float64  `json:"progress"`
	Like       *bool     `json:"like"`
	Dislike    *bool     `json:"dislike"`
	Favorite   *bool     `json:"favorite"`
	Metadata   []byte    `json:"metadata"`
	Permission *string   `json:"permission"`
}

func ToPublicUserMediaState(dbm *postgres_db.UserMedia) PublicUserMediaState {
	return PublicUserMediaState{
		UserID:     dbm.UserID,
		MediaID:    dbm.MediaID,
		Owned:      &dbm.Owned.Bool,
		Created:    dbm.Created.Time,
		Modified:   dbm.Modified.Time,
		Viewed:     &dbm.Viewed.Int32,
		Progress:   &dbm.Progress.Float64,
		Like:       &dbm.Like.Bool,
		Dislike:    &dbm.Dislike.Bool,
		Favorite:   &dbm.Favorite.Bool,
		Metadata:   dbm.Metadata,
		Permission: (*string)(&dbm.Permission.Permissions),
	}
}

type PublicUserCollectionState struct {
	UserID       int32     `json:"user_id"`
	CollectionID int32     `json:"collection_id"`
	Owned        *bool     `json:"owner"`
	Created      time.Time `json:"created"`
	Modified     time.Time `json:"modified"`
	Viewed       *int32    `json:"viewed"`
	Progress     *float64  `json:"progress"`
	Like         *bool     `json:"like"`
	Dislike      *bool     `json:"dislike"`
	Favorite     *bool     `json:"favorite"`
	Metadata     []byte    `json:"metadata"`
	Permission   *string   `json:"permission"`
}

func ToPublicCollectionState(dbm *postgres_db.UserCollection) PublicUserCollectionState {
	return PublicUserCollectionState{
		UserID:       dbm.UserID,
		CollectionID: dbm.CollectionID,
		Owned:        &dbm.Owned.Bool,
		Created:      dbm.Created.Time,
		Modified:     dbm.Modified.Time,
		Viewed:       &dbm.Viewed.Int32,
		Progress:     &dbm.Progress.Float64,
		Like:         &dbm.Like.Bool,
		Dislike:      &dbm.Dislike.Bool,
		Favorite:     &dbm.Favorite.Bool,
		Metadata:     dbm.Metadata,
		Permission:   (*string)(&dbm.Permission.Permissions),
	}
}
