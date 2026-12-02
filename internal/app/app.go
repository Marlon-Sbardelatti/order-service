package app

import (
	"context"
	"fmt"
	"order-service/internal/config"
	"order-service/internal/infrastructure/database/postgres"
	"order-service/internal/infrastructure/database/postgres/db"
	"order-service/internal/infrastructure/server"
	"order-service/internal/infrastructure/tracing"
	"order-service/internal/order"
	"time"

	"github.com/gin-gonic/gin"
)

type App struct {
	Router  *gin.Engine
	cleanup func() error
}

func New(cfg *config.Config) (*App, error) {
	pg, err := postgres.NewClientFromConfig(cfg).Connect()
	if err != nil {
		return nil, err
	}

	shutdownTracing, err := tracing.Init(context.Background())
	if err != nil {
		_ = pg.Connection.Close(context.Background())
		return nil, fmt.Errorf("initializing tracing: %w", err)
	}

	queries := db.New(pg.Connection)
	orderRepository := order.NewPostgresRepository(queries)

	return &App{
		Router: server.NewRouter(
			order.NewOrderHandler(
				order.NewOrderService(orderRepository),
			),
		),
		cleanup: func() error {
			if err := pg.Connection.Close(context.Background()); err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			return shutdownTracing(ctx)
		},
	}, nil

}

func (a *App) Close() error {
	return a.cleanup()
}
