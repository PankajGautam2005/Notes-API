// Package response defines the JSON shapes the API sends back.
package response

// ErrorResponse is the body of every error the API returns.
type ErrorResponse struct {
	Success bool                `json:"success"`
	Message string              `json:"message"`
	Error   string              `json:"error"` // machine-readable code
	Details []ValidationDetails `json:"details,omitempty"`
}

// ValidationDetails explains what is wrong with one request field.
type ValidationDetails struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
