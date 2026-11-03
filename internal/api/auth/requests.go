package auth

type LoginRequest struct {
	UserAgent string
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	Password  string  `json:"password"`
	ProfileID *int32  `json:"profile_id"`
}
