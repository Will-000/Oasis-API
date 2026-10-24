package role

import (
	"Oasis-Go/internal/postgres_db"
	"encoding/json"
	"time"
)

type PublicRole struct {
	ID        int32           `json:"id"`
	Name      string          `json:"name"`
	Privilege int32           `json:"privilege"`
	Created   time.Time       `json:"created"`
	Modified  time.Time       `json:"modified"`
	Metadata  json.RawMessage `json:"metadata"`
}

func ToPublicRole(dbm *postgres_db.Role) PublicRole {
	return PublicRole{
		ID:        dbm.ID,
		Name:      dbm.Name,
		Privilege: dbm.Privilege.Int32,
		Created:   dbm.Created.Time,
		Modified:  dbm.Modified.Time,
		Metadata:  dbm.Metadata,
	}
}
