package order

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

type fakeRepository struct{ order Order }

func (f *fakeRepository) Create(_ context.Context, o *Order) (*Order, error) { return o, nil }

func (f *fakeRepository) FindByID(_ context.Context, _ uuid.UUID) (*Order, error) {
	o := f.order
	return &o, nil
}

func (f *fakeRepository) FindAll(_ context.Context) ([]Order, error) { return []Order{f.order}, nil }

func (f *fakeRepository) Update(_ context.Context, o *Order) (*Order, error) {
	f.order = *o
	return o, nil
}

func (f *fakeRepository) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func TestUpdateKeepsFieldsMissingFromRequest(t *testing.T) {
	repo := &fakeRepository{order: Order{
		ID:            uuid.New(),
		UserID:        uuid.New(),
		Status:        "pending",
		CustomerName:  "Ana",
		CustomerEmail: "ana@example.com",
		TotalAmount:   100,
	}}

	got, err := NewOrderService(repo).Update(context.Background(), repo.order.ID, UpdateOrderRequest{Status: "paid"})
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != "paid" {
		t.Errorf("status = %q, want paid", got.Status)
	}
	if got.CustomerEmail != "ana@example.com" || got.CustomerName != "Ana" || got.TotalAmount != 100 {
		t.Errorf("update apagou campos não informados: %+v", got)
	}
}
