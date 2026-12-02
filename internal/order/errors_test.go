package order

import (
	"errors"
	"fmt"
	"testing"
)

func TestToAPIErrorPreservesCause(t *testing.T) {
	for _, tt := range []struct {
		err    error
		status int
		code   string
	}{
		{ErrOrderNotFound, 404, "ORDER_NOT_FOUND"},
		{ErrOrderAlreadyExists, 409, "ORDER_ALREADY_EXISTS"},
		{ErrOrderUnprocessable, 422, "ORDER_INVALID"},
		{errors.New("database unavailable"), 500, "INTERNAL_SERVER_ERROR"},
	} {
		t.Run(tt.code, func(t *testing.T) {
			cause := fmt.Errorf("repository: %w", tt.err)
			got := toAPIError(cause)
			if got.StatusCode != tt.status || got.Code != tt.code {
				t.Fatalf("got %+v, want %d %s", got, tt.status, tt.code)
			}
			if !errors.Is(got, cause) {
				t.Fatal("mapping lost the original cause")
			}
		})
	}
}
