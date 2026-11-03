package relationships

type UserConnectionRequest struct {
	AID      int32
	BID      int32
	Type     *string
	Metadata []byte
}
