package models

// ErrorResponse is the standardized JSON error envelope returned by all API endpoints.
type ErrorResponse struct {
	Code    string `json:"code" example:"not_found"`
	Message string `json:"message" example:"namespace not found"`
}
