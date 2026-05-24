package siftingio

import "fmt"

// APIError is returned when the API responds with a non-2xx status. Inspect
// Code for the machine-readable reason and Status for the HTTP status.
type APIError struct {
	// Status is the HTTP status code (e.g. 401, 404, 429).
	Status int
	// Code is the machine-readable code from the response body's "error" field.
	Code string
	// Message is the human-readable detail, when provided.
	Message string
	// RequestID is the X-Request-Id response header, if present.
	RequestID string
	// RetryAfter is the number of seconds to wait before retrying (429), if known.
	RetryAfter float64
	// Body is the full parsed error body, including any non-standard fields.
	Body map[string]any
}

func (e *APIError) Error() string {
	if e.Message != "" && e.Message != e.Code {
		return fmt.Sprintf("siftingio: %d %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("siftingio: %d %s", e.Status, e.Code)
}

// ConnectionError wraps a transport-level failure (network error or timeout)
// that produced no HTTP response. Use errors.As to detect it.
type ConnectionError struct {
	// Err is the underlying cause.
	Err error
	// Timeout reports whether the failure was a deadline/timeout.
	Timeout bool
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("siftingio: connection error: %v", e.Err)
}

func (e *ConnectionError) Unwrap() error { return e.Err }
