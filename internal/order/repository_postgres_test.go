package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"order-service/internal/infrastructure/database/postgres/db"
	"order-service/internal/infrastructure/server"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type stubRow struct{ err error }

func (r stubRow) Scan(...any) error { return r.err }

type stubDB struct {
	db.DBTX
	rowErrors []error
	tag       pgconn.CommandTag
	execError error
}

func (d *stubDB) QueryRow(context.Context, string, ...any) pgx.Row {
	err := d.rowErrors[0]
	d.rowErrors = d.rowErrors[1:]
	return stubRow{err: err}
}

func (d *stubDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return d.tag, d.execError
}

func TestPostgresRepositoryTranslatesErrors(t *testing.T) {
	unknown := errors.New("connection refused")
	for _, tt := range []struct {
		name string
		call func(Repository) error
		err  error
		want error
	}{
		{"find missing", func(r Repository) error {
			_, err := r.FindByID(context.Background(), uuid.New())
			return err
		}, fmt.Errorf("scan: %w", pgx.ErrNoRows), ErrOrderNotFound},
		{"update missing", func(r Repository) error {
			_, err := r.Update(context.Background(), &Order{})
			return err
		}, pgx.ErrNoRows, ErrOrderNotFound},
		{"create duplicate", func(r Repository) error {
			_, err := r.Create(context.Background(), &Order{})
			return err
		}, fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23505", ConstraintName: "orders_pkey"}), ErrOrderAlreadyExists},
		{"create invalid amount", func(r Repository) error {
			_, err := r.Create(context.Background(), &Order{})
			return err
		}, &pgconn.PgError{Code: "23514", ConstraintName: "orders_total_amount_check"}, ErrOrderUnprocessable},
		{"update invalid status", func(r Repository) error {
			_, err := r.Update(context.Background(), &Order{})
			return err
		}, &pgconn.PgError{Code: "23514", ConstraintName: "orders_status_check"}, ErrOrderUnprocessable},
		{"unexpected constraint", func(r Repository) error {
			_, err := r.Create(context.Background(), &Order{})
			return err
		}, &pgconn.PgError{Code: "23505", ConstraintName: "unrelated_key"}, nil},
		{"unknown failure", func(r Repository) error {
			_, err := r.FindByID(context.Background(), uuid.New())
			return err
		}, unknown, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			driver := &stubDB{rowErrors: []error{tt.err}}
			err := tt.call(NewPostgresRepository(db.New(driver)))
			if !errors.Is(err, tt.err) {
				t.Fatalf("lost database cause: %v", err)
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			if tt.want == nil && (errors.Is(err, ErrOrderNotFound) ||
				errors.Is(err, ErrOrderAlreadyExists) || errors.Is(err, ErrOrderUnprocessable)) {
				t.Fatalf("unexpected domain mapping: %v", err)
			}
		})
	}
}

func TestPostgresRepositoryDeleteChecksAffectedRows(t *testing.T) {
	unknown := errors.New("connection refused")
	for _, tt := range []struct {
		name string
		tag  string
		err  error
		want error
	}{
		{"missing", "DELETE 0", nil, ErrOrderNotFound},
		{"deleted", "DELETE 1", nil, nil},
		{"database error", "", unknown, unknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			driver := &stubDB{tag: pgconn.NewCommandTag(tt.tag), execError: tt.err}
			err := NewPostgresRepository(db.New(driver)).Delete(context.Background(), uuid.New())
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestPostgresErrorsReachHTTPMiddleware(t *testing.T) {
	const path = "/api/v1/orders/d175cdfb-abd3-44e4-9f2d-672cb569568c"
	for _, tt := range []struct {
		name, method, body string
		driver             *stubDB
		status             int
		code               string
	}{
		{"missing order", http.MethodGet, "", &stubDB{rowErrors: []error{pgx.ErrNoRows}}, 404, "ORDER_NOT_FOUND"},
		{"missing delete", http.MethodDelete, "", &stubDB{tag: pgconn.NewCommandTag("DELETE 0")}, 404, "ORDER_NOT_FOUND"},
		{"update disappears", http.MethodPut, `{}`, &stubDB{rowErrors: []error{nil, pgx.ErrNoRows}}, 404, "ORDER_NOT_FOUND"},
		{"update invalid status", http.MethodPut, `{"status":"unknown"}`,
			&stubDB{rowErrors: []error{nil, &pgconn.PgError{Code: "23514", ConstraintName: "orders_status_check"}}}, 422, "ORDER_INVALID"},
		{"database unavailable", http.MethodGet, "",
			&stubDB{rowErrors: []error{errors.New("connection refused")}}, 500, "INTERNAL_SERVER_ERROR"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewPostgresRepository(db.New(tt.driver))
			router := server.NewRouter(NewOrderHandler(NewOrderService(repo)))
			req := httptest.NewRequest(tt.method, path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			if recorder.Code != tt.status || !strings.Contains(recorder.Body.String(), `"code":"`+tt.code+`"`) {
				t.Fatalf("response = %d %s, want %d %s", recorder.Code, recorder.Body, tt.status, tt.code)
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Errorf("Content-Type = %q, want application/problem+json", got)
			}
			var problem struct {
				Status int `json:"status"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
				t.Fatal(err)
			}
			if problem.Status != tt.status {
				t.Errorf("body status = %d, want %d", problem.Status, tt.status)
			}
			if strings.Contains(recorder.Body.String(), "connection refused") {
				t.Fatal("database error exposed to client")
			}
		})
	}
}
