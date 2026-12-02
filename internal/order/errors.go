package order

import (
	"errors"
	"order-service/internal/apierrors"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrOrderAlreadyExists = errors.New("order already exists")
	ErrOrderUnprocessable = errors.New("invalid order data")
)

func toAPIError(err error) apierrors.APIError {
	apiErr := apierrors.Internal()
	switch {
	case errors.Is(err, ErrOrderNotFound):
		apiErr = apierrors.NotFound("ORDER_NOT_FOUND", "order not found")
	case errors.Is(err, ErrOrderAlreadyExists):
		apiErr = apierrors.Conflict("ORDER_ALREADY_EXISTS", "order already exists")
	case errors.Is(err, ErrOrderUnprocessable):
		apiErr = apierrors.UnprocessableEntity("ORDER_INVALID", "invalid order data")
	}
	return apiErr.WithCause(err)
}
