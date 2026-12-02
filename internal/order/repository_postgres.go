package order

import (
	"context"
	"errors"
	"fmt"
	"order-service/internal/infrastructure/database/postgres/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type postgresRepository struct {
	queries *db.Queries
}

func NewPostgresRepository(queries *db.Queries) Repository {
	return &postgresRepository{
		queries: queries,
	}
}

func (r *postgresRepository) Create(ctx context.Context, order *Order) (*Order, error) {
	result, err := r.queries.CreateOrder(ctx, db.CreateOrderParams{
		UserID:        order.UserID,
		CustomerName:  order.CustomerName,
		CustomerEmail: order.CustomerEmail,
		TotalAmount:   order.TotalAmount,
	})

	if err != nil {
		return nil, mapPostgresError(err)
	}

	created := toDomainOrder(result)
	return &created, nil
}

func (r *postgresRepository) FindByID(ctx context.Context, id uuid.UUID) (*Order, error) {
	result, err := r.queries.GetOrder(ctx, id)
	if err != nil {
		return nil, mapPostgresError(err)
	}

	order := toDomainOrder(result)

	return &order, nil
}

func (r *postgresRepository) FindAll(ctx context.Context) ([]Order, error) {
	results, err := r.queries.ListOrders(ctx)
	if err != nil {
		return nil, err
	}

	orders := make([]Order, 0, len(results))
	for _, result := range results {
		orders = append(orders, toDomainOrder(result))
	}

	return orders, nil
}

func (r *postgresRepository) Update(ctx context.Context, order *Order) (*Order, error) {
	result, err := r.queries.UpdateOrder(ctx, db.UpdateOrderParams{
		ID:            order.ID,
		UserID:        order.UserID,
		Status:        order.Status,
		CustomerName:  order.CustomerName,
		CustomerEmail: order.CustomerEmail,
		TotalAmount:   order.TotalAmount,
	})

	if err != nil {
		return nil, mapPostgresError(err)
	}

	updated := toDomainOrder(result)
	return &updated, nil
}

func (r *postgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	rows, err := r.queries.DeleteOrder(ctx, id)
	if err != nil {
		return mapPostgresError(err)
	}
	if rows == 0 {
		return ErrOrderNotFound
	}
	return nil
}

func mapPostgresError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %w", ErrOrderNotFound, err)
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch {
		case pgErr.Code == "23505" && pgErr.ConstraintName == "orders_pkey":
			return fmt.Errorf("%w: %w", ErrOrderAlreadyExists, err)
		case pgErr.Code == "23514" &&
			(pgErr.ConstraintName == "orders_status_check" || pgErr.ConstraintName == "orders_total_amount_check"):
			return fmt.Errorf("%w: %w", ErrOrderUnprocessable, err)
		}
	}
	return err
}

func toDomainOrder(order db.Order) Order {
	return Order{
		ID:            order.ID,
		UserID:        order.UserID,
		Status:        order.Status,
		CustomerName:  order.CustomerName,
		CustomerEmail: order.CustomerEmail,
		TotalAmount:   order.TotalAmount,
		CreatedAt:     order.CreatedAt.Time,
		UpdatedAt:     order.UpdatedAt.Time,
	}
}
