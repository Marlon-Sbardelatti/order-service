package order

import "github.com/google/uuid"

type CreateOrderRequest struct {
	UserID        uuid.UUID `json:"user_id" binding:"required"`
	Status        string    `json:"status"`
	CustomerName  string    `json:"customer_name" binding:"required"`
	CustomerEmail string    `json:"customer_email" binding:"required"`
	TotalAmount   int64     `json:"total_amount" binding:"required"`
}

type UpdateOrderRequest struct {
	UserID        uuid.UUID `json:"user_id"`
	Status        string    `json:"status"`
	CustomerName  string    `json:"customer_name"`
	CustomerEmail string    `json:"customer_email"`
	TotalAmount   int64     `json:"total_amount"`
}
