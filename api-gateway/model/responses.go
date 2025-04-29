package model

// ErrorResponse defines the structure of an error response
// This is to prevent Swagger showing placeholder props in the UI
type ErrorResponse struct {
	Error string `json:"error" example:"Bad request - invalid input"`
}
