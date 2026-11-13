package media

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type MediaState struct {
	ProfileID  int32           `json:"profile_id"`
	MediaID    int32           `json:"media_id"`
	Created    time.Time       `json:"created"`
	Modified   time.Time       `json:"modified"`
	Viewed     int32           `json:"viewed"`
	Progress   float64         `json:"progress"`
	Like       bool            `json:"like"`
	Dislike    bool            `json:"dislike"`
	Favorite   bool            `json:"favorite"`
	Public     bool            `json:"public"`
	Permission int32           `json:"permission"`
	Metadata   json.RawMessage `json:"metadata"`
}

type MediaStateRequest struct {
	ProfileID  *int32          `json:"profile_id"`
	MediaID    *int32          `json:"media_id"`
	Created    *time.Time      `json:"created"`
	Modified   *time.Time      `json:"modified"`
	Viewed     *int32          `json:"viewed"`
	Progress   *float64        `json:"progress"`
	Like       *bool           `json:"like"`
	Dislike    *bool           `json:"dislike"`
	Favorite   *bool           `json:"favorite"`
	Public     *bool           `json:"public"`
	Permission *int32          `json:"permission"`
	Metadata   json.RawMessage `json:"metadata"`
}

type MediaStateParameters struct {
	ProfileID  pgtype.Int4        `json:"profile_id"`
	MediaID    pgtype.Int4        `json:"media_id"`
	Created    pgtype.Timestamptz `json:"created"`
	Modified   pgtype.Timestamptz `json:"modified"`
	Viewed     pgtype.Int4        `json:"viewed"`
	Progress   pgtype.Float8      `json:"progress"`
	Like       pgtype.Bool        `json:"like"`
	Dislike    pgtype.Bool        `json:"dislike"`
	Favorite   pgtype.Bool        `json:"favorite"`
	Public     pgtype.Bool        `json:"public"`
	Permission pgtype.Int4        `json:"permission"`
	Metadata   json.RawMessage    `json:"metadata"`
}

func ToMediaState(dbm *postgres_db.ProfileMedia) MediaState {
	return MediaState{
		ProfileID:  dbm.ProfileID,
		MediaID:    dbm.MediaID,
		Created:    dbm.Created.Time,
		Modified:   dbm.Modified.Time,
		Viewed:     dbm.Viewed,
		Progress:   dbm.Progress,
		Like:       dbm.Like,
		Dislike:    dbm.Dislike,
		Favorite:   dbm.Favorite,
		Public:     dbm.Public,
		Permission: dbm.Permission,
		Metadata:   dbm.Metadata,
	}
}

func ToMediaStateParameter(req *MediaStateRequest) MediaStateParameters {
	return MediaStateParameters{
		ProfileID:  util.ToPgInt4(req.ProfileID),
		MediaID:    util.ToPgInt4(req.MediaID),
		Created:    util.ToPgTimestamptz(req.Created),
		Modified:   util.ToPgTimestamptz(req.Modified),
		Viewed:     util.ToPgInt4(req.Viewed),
		Progress:   util.ToPgFloat8(req.Progress),
		Like:       util.ToPgBool(req.Like),
		Dislike:    util.ToPgBool(req.Dislike),
		Favorite:   util.ToPgBool(req.Favorite),
		Public:     util.ToPgBool(req.Public),
		Permission: util.ToPgInt4(req.Permission),
		Metadata:   req.Metadata,
	}
}
