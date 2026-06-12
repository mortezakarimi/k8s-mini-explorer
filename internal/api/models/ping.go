package models

// PingResponse is returned by the liveness check endpoint.
type PingResponse struct {
	Message string `json:"message" example:"pong"`
}
