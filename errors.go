package filmstills

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Kinds of API errors, for errors.Is: errors.Is(err, filmstills.ErrNotFound).
var (
	// ErrInvalidRequest: 400, 409 or 422, something in the request is wrong; Details["field"] names it when known.
	ErrInvalidRequest = errors.New("filmstills: invalid request")
	// ErrAuthentication: 401, no API key, or the key is wrong or revoked.
	ErrAuthentication = errors.New("filmstills: authentication failed")
	// ErrPermissionDenied: 403, the account may not do this.
	ErrPermissionDenied = errors.New("filmstills: permission denied")
	// ErrNotFound: 404 or 410, there is no such shot, film, clip or folder, or it was removed.
	ErrNotFound = errors.New("filmstills: not found")
	// ErrRateLimit: 429, too many requests; RetryAfter says how long to wait.
	ErrRateLimit = errors.New("filmstills: rate limited")
	// ErrQuotaExceeded: 429 quota_exceeded, the plan's calls, searches, downloads or clips are used up until
	// Details["resets_at"]. It is an ErrRateLimit too.
	ErrQuotaExceeded = errors.New("filmstills: quota exceeded")
	// ErrServer: 5xx, a problem on our side.
	ErrServer = errors.New("filmstills: server error")
)

// APIError is an error answer of the API. Code is stable and meant for programs, Message is for people.
type APIError struct {
	Status  int
	Code    string
	Message string
	Details map[string]any
	// RetryAfter is how long to wait before another try, when the API said so; zero when it did not.
	RetryAfter time.Duration
	// HasRetryAfter tells a Retry-After of zero from none.
	HasRetryAfter bool
}

func (e *APIError) Error() string {
	return fmt.Sprintf("filmstills: %d %s: %s", e.Status, e.Code, e.Message)
}

// Is makes errors.Is(err, ErrNotFound) and the other kinds work.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrQuotaExceeded:
		return e.Code == "quota_exceeded"
	case ErrRateLimit:
		return e.Status == 429
	case ErrAuthentication:
		return e.Status == 401
	case ErrPermissionDenied:
		return e.Status == 403
	case ErrNotFound:
		return e.Status == 404 || e.Status == 410
	case ErrInvalidRequest:
		return e.Status == 400 || e.Status == 409 || e.Status == 422
	case ErrServer:
		return e.Status >= 500
	}
	return false
}

// ConnectionError means the API could not be reached, or did not answer in time.
type ConnectionError struct {
	Err error
}

func (e *ConnectionError) Error() string {
	return "filmstills: could not reach the API: " + e.Err.Error()
}

func (e *ConnectionError) Unwrap() error { return e.Err }

// ClipError means the clip could not be made, or was not ready in time.
type ClipError struct {
	Message string
}

func (e *ClipError) Error() string { return "filmstills: " + e.Message }

// errorFrom reads the error answer {"error": {"code", "message", "details"}}; anything else becomes unexpected_response.
func errorFrom(status int, body []byte, retryAfter *float64) *APIError {
	var answer struct {
		Error struct {
			Code    any `json:"code"`
			Message any `json:"message"`
			Details any `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &answer)
	err := &APIError{Status: status, Code: "unexpected_response", Message: fmt.Sprintf("The API answered %d.", status), Details: map[string]any{}}
	if code, ok := answer.Error.Code.(string); ok {
		err.Code = code
	}
	if message, ok := answer.Error.Message.(string); ok {
		err.Message = message
	}
	if details, ok := answer.Error.Details.(map[string]any); ok {
		err.Details = details
	}
	if retryAfter != nil {
		err.RetryAfter = time.Duration(*retryAfter * float64(time.Second))
		err.HasRetryAfter = true
	}
	return err
}
