package apierrors

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIError struct {
	StatusCode int               `json:"-"`
	Code       string            `json:"code"`
	Message    string            `json:"message"`
	Details    map[string]string `json:"details,omitempty"`
	cause      error
}

func (e APIError) Error() string { return e.Message }

func (e APIError) Unwrap() error { return e.cause }

func (e APIError) WithCause(err error) APIError {
	e.cause = err
	return e
}

func newError(statusCode int, code, message string, details map[string]string) APIError {
	return APIError{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
		Details:    details,
	}
}

func BadRequest(message string, details map[string]string) APIError {
	return newError(http.StatusBadRequest, "REQUEST_INVALID", message, details)
}

func UnprocessableEntity(code, message string) APIError {
	return newError(http.StatusUnprocessableEntity, code, message, nil)
}

func NotFound(code, message string) APIError {
	return newError(http.StatusNotFound, code, message, nil)
}

func Conflict(code, message string) APIError {
	return newError(http.StatusConflict, code, message, nil)
}

func MethodNotAllowed() APIError {
	return newError(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed", nil)
}

func Internal() APIError {
	return newError(
		http.StatusInternalServerError,
		"INTERNAL_SERVER_ERROR",
		"an unexpected error occurred",
		nil,
	)
}

type problemDetails struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Detail   string            `json:"detail"`
	Instance string            `json:"instance"`
	Code     string            `json:"code"`
	Details  map[string]string `json:"details,omitempty"`
}

// Write logs server errors without exposing their cause in the response.
func Write(c *gin.Context, apiErr APIError) {
	if apiErr.StatusCode >= http.StatusInternalServerError {
		cause := errors.Unwrap(apiErr)
		if cause == nil {
			cause = apiErr
		}
		slog.Error(
			"request failed",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", apiErr.StatusCode,
			"error", cause,
		)
	}

	c.Header("Content-Type", "application/problem+json")
	c.JSON(apiErr.StatusCode, problemDetails{
		Type:     "about:blank",
		Title:    http.StatusText(apiErr.StatusCode),
		Status:   apiErr.StatusCode,
		Detail:   apiErr.Message,
		Instance: c.Request.URL.Path,
		Code:     apiErr.Code,
		Details:  apiErr.Details,
	})
}
