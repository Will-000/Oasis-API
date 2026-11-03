package collections

import (
	"Oasis-Go/internal/postgres_db"
	"time"
)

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

func ToPublicCollectionState(dbm *postgres_db.ProfileCollection) PublicUserCollectionState {
	return PublicUserCollectionState{
		UserID:       dbm.ProfileID,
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
		Permission:   &dbm.Permission.String,
	}
}
