package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type testRoutes func(*gin.RouterGroup)

func (routes testRoutes) RegisterRoutes(group *gin.RouterGroup) { routes(group) }

func TestRecovery(t *testing.T) {
	for _, tt := range []struct {
		name        string
		handler     gin.HandlerFunc
		status      int
		body        string
		contentType string
	}{
		{
			name: "panic before output",
			handler: func(c *gin.Context) {
				c.Header("Content-Type", "text/plain")
				c.Status(http.StatusCreated)
				panic("private panic information")
			},
			status:      http.StatusInternalServerError,
			body:        `{"type":"about:blank","title":"Internal Server Error","status":500,"detail":"an unexpected error occurred","instance":"/api/v1/test","code":"INTERNAL_SERVER_ERROR"}`,
			contentType: "application/problem+json",
		},
		{
			name: "panic after text output",
			handler: func(c *gin.Context) {
				c.String(http.StatusAccepted, "already sent")
				panic("private panic information")
			},
			status:      http.StatusAccepted,
			body:        "already sent",
			contentType: "text/plain; charset=utf-8",
		},
		{
			name: "panic after JSON output",
			handler: func(c *gin.Context) {
				c.JSON(http.StatusAccepted, gin.H{"accepted": true})
				panic("private panic information")
			},
			status:      http.StatusAccepted,
			body:        `{"accepted":true}`,
			contentType: "application/json; charset=utf-8",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })

			router := NewRouter(testRoutes(func(group *gin.RouterGroup) {
				group.GET("/test", tt.handler)
			}))
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/test?token=private", nil))

			if recorder.Code != tt.status {
				t.Errorf("status = %d, want %d", recorder.Code, tt.status)
			}
			if got := recorder.Header().Get("Content-Type"); got != tt.contentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.contentType)
			}
			if tt.status == http.StatusInternalServerError {
				var got, want map[string]any
				if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("body = %v, want %v", got, want)
				}
			} else if recorder.Body.String() != tt.body {
				t.Errorf("body = %q, want %q", recorder.Body.String(), tt.body)
			}
			if strings.Count(logs.String(), "\n") != 1 {
				t.Fatalf("want one panic log, got %s", &logs)
			}
			if !strings.Contains(logs.String(), "private panic information") ||
				!strings.Contains(logs.String(), "server_test.go") {
				t.Errorf("panic log lost panic information or stack: %s", &logs)
			}
		})
	}
}

func TestNoContentResponseIsUntouched(t *testing.T) {
	router := NewRouter(testRoutes(func(group *gin.RouterGroup) {
		group.DELETE("/test", func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		})
	}))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/api/v1/test", nil))
	if recorder.Code != http.StatusNoContent || recorder.Body.Len() != 0 {
		t.Fatalf("response = %d %s, want empty 204", recorder.Code, recorder.Body)
	}
	if got := recorder.Header().Get("Content-Type"); got != "" {
		t.Errorf("Content-Type = %q, want none", got)
	}
}
