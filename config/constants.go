package config

import "time"

const PORT = ":3001"

const (
	ACCESS_TOKEN_DURATION  = 15 * time.Minute
	REFRESH_TOKEN_DURATION = 7 * 24 * time.Hour
	FRONTEND_URL           = "http://localhost:5173"
)
