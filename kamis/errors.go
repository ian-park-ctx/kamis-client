package kamis

import "fmt"

// APIError represents a logical error returned by KAMIS (e.g. 000/001/200/900).
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message == "" {
		return fmt.Sprintf("kamis api error code=%s", e.Code)
	}
	return fmt.Sprintf("kamis api error code=%s message=%s", e.Code, e.Message)
}

