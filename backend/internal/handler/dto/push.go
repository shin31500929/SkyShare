package dto

// PUT /devices/push-token
type RegisterPushTokenRequest struct {
	Token     string   `json:"token"`
	Platform  string   `json:"platform"`  // ios / android
	TimeZone  string   `json:"time_zone"` // IANA名
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// DELETE /devices/push-token
type UnregisterPushTokenRequest struct {
	Token string `json:"token"`
}
