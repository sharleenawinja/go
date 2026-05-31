package orders

import (
	"context"

	repo "github.com/sharleen/ecommerce/internal/adapters/postgresql/sqlc"
)

type OrderItem struct {
	ProductID int64 `json:"productId"`
	Quantity int32 `json:"quantity"`
}

type createOrderParams struct {
	CustomerId int64 `json:"customerId"`
	Items []OrderItem `json:"items"`
}

type Service interface {
	PlaceOrder (ctx context.Context, tempOrder createOrderParams) (repo.Order, error)
}