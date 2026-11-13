package relationships

import (
	"Oasis-Go/internal/postgres_db"
	"Oasis-Go/internal/util"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Relationship struct {
	SenderID   int32           `json:"sender_id"`
	ReceiverID int32           `json:"receiver_id"`
	Type       string          `json:"type"`
	Created    time.Time       `json:"created"`
	Modified   time.Time       `json:"modified"`
	Public     bool            `json:"public"`
	Blocked    bool            `json:"blocked"`
	Metadata   json.RawMessage `json:"metadata"`
}

type RelationshipRequest struct {
	SenderID   *int32          `json:"sender_id"`
	ReceiverID *int32          `json:"receiver_id"`
	Type       *string         `json:"type"`
	Created    *time.Time      `json:"created"`
	Modified   *time.Time      `json:"modified"`
	Public     *bool           `json:"public"`
	Blocked    *bool           `json:"blocked"`
	Metadata   json.RawMessage `json:"metadata"`
}

type RelationshipParameters struct {
	SenderID   pgtype.Int4        `json:"sender_id"`
	ReceiverID pgtype.Int4        `json:"receiver_id"`
	Type       pgtype.Text        `json:"type"`
	Created    pgtype.Timestamptz `json:"created"`
	Modified   pgtype.Timestamptz `json:"modified"`
	Public     pgtype.Bool        `json:"public"`
	Blocked    pgtype.Bool        `json:"blocked"`
	Metadata   json.RawMessage    `json:"metadata"`
}

func ToRelation(dbm *postgres_db.ProfileProfile) Relationship {
	return Relationship{
		SenderID:   dbm.SendProfile,
		ReceiverID: dbm.ReceiveProfile,
		Type:       dbm.Type,
		Created:    dbm.Created.Time,
		Modified:   dbm.Modified.Time,
		Public:     dbm.Public,
		Blocked:    dbm.Blocked,
		Metadata:   dbm.Metadata,
	}
}

func ToRelationParameter(req *RelationshipRequest) RelationshipParameters {
	return RelationshipParameters{
		SenderID:   util.ToPgInt4(req.SenderID),
		ReceiverID: util.ToPgInt4(req.ReceiverID),
		Type:       util.ToPgText(req.Type),
		Created:    util.ToPgTimestamptz(req.Created),
		Modified:   util.ToPgTimestamptz(req.Modified),
		Public:     util.ToPgBool(req.Public),
		Blocked:    util.ToPgBool(req.Blocked),
		Metadata:   req.Metadata,
	}
}
