package order

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"order-service/internal/infrastructure/server"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type failingRepository struct{ err error }

func (r failingRepository) FindAll(context.Context) ([]Order, error) {
	return nil, r.err
}

func (r failingRepository) FindByID(context.Context, uuid.UUID) (*Order, error) {
	return nil, r.err
}

func (r failingRepository) Create(context.Context, *Order) (*Order, error) {
	return nil, r.err
}

func (r failingRepository) Update(context.Context, *Order) (*Order, error) {
	return nil, r.err
}

func (r failingRepository) Delete(context.Context, uuid.UUID) error {
	return r.err
}

func TestOrderErrorResponses(t *testing.T) {
	const id = "d175cdfb-abd3-44e4-9f2d-672cb569568c"
	for _, tt := range []struct {
		name, method, path, body string
		err                      error
		status                   int
		code, detail             string
	}{
		{"list failure", "GET", "/orders", "", ErrOrderNotFound, 500,
			"INTERNAL_SERVER_ERROR", "an unexpected error occurred"},
		{"missing order", "GET", "/orders/" + id, "", ErrOrderNotFound, 404,
			"ORDER_NOT_FOUND", "order not found"},
		{"duplicate order", "POST", "/orders",
			`{"user_id":"` + id + `","customer_name":"Ana","customer_email":"ana@example.com","total_amount":100}`,
			ErrOrderAlreadyExists, 409, "ORDER_ALREADY_EXISTS", "order already exists"},
		{"invalid order", "PUT", "/orders/" + id, `{}`, ErrOrderUnprocessable, 422,
			"ORDER_INVALID", "invalid order data"},
		{"delete missing order", "DELETE", "/orders/" + id, "", ErrOrderNotFound, 404,
			"ORDER_NOT_FOUND", "order not found"},
		{"invalid get id", "GET", "/orders/invalid", "", nil, 400,
			"REQUEST_INVALID", "invalid order id"},
		{"invalid update id", "PUT", "/orders/invalid", `{}`, nil, 400,
			"REQUEST_INVALID", "invalid order id"},
		{"invalid delete id", "DELETE", "/orders/invalid", "", nil, 400,
			"REQUEST_INVALID", "invalid order id"},
		{"invalid create body", "POST", "/orders", `{`, nil, 400,
			"REQUEST_INVALID", "invalid request body"},
		{"invalid update body", "PUT", "/orders/" + id, `{`, nil, 400,
			"REQUEST_INVALID", "invalid request body"},
		{"missing route", "GET", "/missing", "", nil, 404,
			"ROUTE_NOT_FOUND", "route not found"},
		{"unsupported method", "PATCH", "/orders/" + id, "", nil, 405,
			"METHOD_NOT_ALLOWED", "method not allowed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			router := server.NewRouter(NewOrderHandler(NewOrderService(failingRepository{err: tt.err})))
			req := httptest.NewRequest(tt.method, "/api/v1"+tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			if recorder.Code != tt.status {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Errorf("Content-Type = %q, want application/problem+json", got)
			}
			var got map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{
				"type": "about:blank", "title": http.StatusText(tt.status),
				"status": float64(tt.status), "detail": tt.detail,
				"instance": "/api/v1" + tt.path, "code": tt.code,
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("body = %v, want %v", got, want)
			}
		})
	}
}
