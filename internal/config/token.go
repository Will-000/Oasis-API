package config

import "time"

const (
	RefreshTokenDuration time.Duration = 24 * time.Hour * 30
	ProfileTokenDuration time.Duration = time.Minute * 30
)
