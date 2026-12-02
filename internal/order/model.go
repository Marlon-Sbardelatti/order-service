package order

import (
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	Status        string
	CustomerName  string
	CustomerEmail string
	TotalAmount   int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
