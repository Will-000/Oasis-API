package relationships

import (
	"Oasis-Go/internal/postgres_db"
	"time"
)

type PublicUserConnection struct {
	AID      int32     `json:"a_id"`
	BID      int32     `json:"b_id"`
	Type     string    `json:"type"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
	Metadata []byte    `json:"metadata"`
}

func ToPublicUserConnection(dbm *postgres_db.ProfileProfile) PublicUserConnection {
	return PublicUserConnection{
		AID:      dbm.SendProfile,
		BID:      dbm.ReceiveProfile,
		Type:     dbm.Type,
		Created:  dbm.Created.Time,
		Modified: dbm.Modified.Time,
		Metadata: dbm.Metadata,
	}
}
