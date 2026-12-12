package account

import (
	"encoding/json"
	"time"
)

type Account struct {
	ID       *int32          `json:"id"`
	Password *string         `json:"password"`
	Email    *string         `json:"email"`
	Phone    *string         `json:"phone"`
	Created  *time.Time      `json:"created"`
	Modified *time.Time      `json:"modified"`
	Deleted  *time.Time      `json:"deleted"`
	Metadata json.RawMessage `json:"metadata"`
}

type AccountPublic struct {
}
