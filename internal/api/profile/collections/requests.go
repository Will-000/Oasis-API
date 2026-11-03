package collections

type UserCollectionStateRequest struct {
	UserID       int32    `json:"user_id"`
	CollectionID int32    `json:"collection_id"`
	Viewed       *int32   `json:"viewed"`
	Progress     *float64 `json:"progress"`
	Like         *bool    `json:"like"`
	Dislike      *bool    `json:"dislike"`
	Favorite     *bool    `json:"favorite"`
	Metadata     []byte   `json:"metadata"`
}
