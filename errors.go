package omnider

import "fmt"

// Error is the base Omnider SDK error.
type Error struct {
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// APIError is returned for non-2xx HTTP responses.
type APIError struct {
	StatusCode int
	Body       any
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("omnider: API request failed with status %d", e.StatusCode)
}
