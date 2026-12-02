package order

import (
	"context"

	"github.com/google/uuid"
)

type OrderService struct {
	repository Repository
}

func NewOrderService(repository Repository) *OrderService {
	return &OrderService{repository: repository}
}

func (s *OrderService) FindAll(ctx context.Context) ([]Order, error) {
	orders, err := s.repository.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *OrderService) FindByID(ctx context.Context, id uuid.UUID) (*Order, error) {
	order, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *OrderService) Create(ctx context.Context, req CreateOrderRequest) (*Order, error) {
	createOrder := &Order{
		UserID:        req.UserID,
		Status:        req.Status,
		CustomerName:  req.CustomerName,
		CustomerEmail: req.CustomerEmail,
		TotalAmount:   req.TotalAmount,
	}

	order, err := s.repository.Create(ctx, createOrder)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *OrderService) Update(ctx context.Context, id uuid.UUID, req UpdateOrderRequest) (*Order, error) {
	order, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.UserID != uuid.Nil {
		order.UserID = req.UserID
	}
	if req.Status != "" {
		order.Status = req.Status
	}
	if req.CustomerName != "" {
		order.CustomerName = req.CustomerName
	}
	if req.CustomerEmail != "" {
		order.CustomerEmail = req.CustomerEmail
	}
	if req.TotalAmount != 0 {
		order.TotalAmount = req.TotalAmount
	}

	return s.repository.Update(ctx, order)
}

func (s *OrderService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repository.Delete(ctx, id)
}
