package apierrors

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMiddleware(t *testing.T) {
	for _, tt := range []struct {
		name    string
		handler gin.HandlerFunc
		status  int
		body    string
		logged  string
	}{
		{
			name: "wrapped API error preserves details",
			handler: func(c *gin.Context) {
				c.Error(fmt.Errorf("create: %w", BadRequest("invalid request body", map[string]string{"email": "required"})))
			},
			status: 400,
			body:   `{"type":"about:blank","title":"Bad Request","status":400,"detail":"invalid request body","instance":"/","code":"REQUEST_INVALID","details":{"email":"required"}}`,
		},
		{
			name: "unknown error is private",
			handler: func(c *gin.Context) {
				c.Error(errors.New("database password leaked"))
			},
			status: 500,
			body:   `{"type":"about:blank","title":"Internal Server Error","status":500,"detail":"an unexpected error occurred","instance":"/","code":"INTERNAL_SERVER_ERROR"}`,
			logged: "database password leaked",
		},
		{
			name: "typed internal error logs cause",
			handler: func(c *gin.Context) {
				c.Error(Internal().WithCause(errors.New("connection refused")))
			},
			status: 500,
			body:   `{"type":"about:blank","title":"Internal Server Error","status":500,"detail":"an unexpected error occurred","instance":"/","code":"INTERNAL_SERVER_ERROR"}`,
			logged: "connection refused",
		},
		{
			name: "internal error without cause",
			handler: func(c *gin.Context) {
				c.Error(Internal())
			},
			status: 500,
			body:   `{"type":"about:blank","title":"Internal Server Error","status":500,"detail":"an unexpected error occurred","instance":"/","code":"INTERNAL_SERVER_ERROR"}`,
			logged: "an unexpected error occurred",
		},
		{
			name: "first error determines response",
			handler: func(c *gin.Context) {
				c.Error(NotFound("ORDER_NOT_FOUND", "order not found"))
				c.Error(Conflict("ORDER_ALREADY_EXISTS", "order already exists"))
			},
			status: 404,
			body:   `{"type":"about:blank","title":"Not Found","status":404,"detail":"order not found","instance":"/","code":"ORDER_NOT_FOUND"}`,
		},
		{
			name: "written response is untouched",
			handler: func(c *gin.Context) {
				c.String(http.StatusAccepted, "already sent")
				c.Error(BadRequest("too late", nil))
			},
			status: 202,
			body:   "already sent",
		},
		{
			name: "success is untouched",
			handler: func(c *gin.Context) {
				c.String(http.StatusOK, "ok")
			},
			status: 200,
			body:   "ok",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })

			router := gin.New()
			router.Use(Middleware())
			router.GET("/", tt.handler)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/?token=private", nil))

			if recorder.Code != tt.status {
				t.Fatalf("response = %d %s, want %d %s", recorder.Code, recorder.Body, tt.status, tt.body)
			}
			if tt.status >= 400 {
				if got := recorder.Header().Get("Content-Type"); got != "application/problem+json" {
					t.Errorf("Content-Type = %q, want application/problem+json", got)
				}
				var got, want map[string]any
				if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("body = %s, want %s", recorder.Body, tt.body)
				}
			} else if recorder.Body.String() != tt.body {
				t.Errorf("body = %q, want %q", recorder.Body.String(), tt.body)
			} else if got := recorder.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
				t.Errorf("success Content-Type changed: %q", got)
			}
			if tt.logged == "" {
				if logs.Len() != 0 {
					t.Fatalf("unexpected error log: %s", &logs)
				}
			} else if !strings.Contains(logs.String(), tt.logged) || strings.Count(logs.String(), "\n") != 1 {
				t.Fatalf("want one log containing %q, got %s", tt.logged, &logs)
			}
		})
	}
}

func TestAPIErrorPreservesCause(t *testing.T) {
	cause := errors.New("connection refused")
	apiErr := Internal().WithCause(cause)
	if !errors.Is(apiErr, cause) {
		t.Fatal("APIError lost its cause")
	}
	if apiErr.Error() != "an unexpected error occurred" {
		t.Fatalf("Error() exposed cause: %s", apiErr.Error())
	}
}
