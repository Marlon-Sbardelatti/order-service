package postgres

import (
	"context"
	"fmt"
	"order-service/internal/config"
	"time"
	"github.com/jackc/pgx/v5"
)

type Client struct {
	DatabaseURL string
}

func NewClientFromConfig(cfg *config.Config) *Client {
	return &Client{
		DatabaseURL: cfg.DatabaseURL,
	}
}

type Postgres struct {
	Connection *pgx.Conn
}

func (c *Client) Connect() (*Postgres, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	conn, err := pgx.Connect(ctx, c.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connecting to postgres: %w", err)

	}

	return &Postgres{
		Connection: conn,
	}, nil
}
