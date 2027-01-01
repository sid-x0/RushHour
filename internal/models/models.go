package models

import (
	"time"
	"github.com/google/uuid"
)

type OrderStatus string

const (
	StatusPendingPayment OrderStatus = "PENDING_PAYMENT"
	StatusPaid           OrderStatus = "PAID"
	StatusCancelled      OrderStatus = "CANCELLED"
	StatusExpired        OrderStatus = "EXPIRED"
)

type Product struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	TotalStock int       `json:"total_stock"`
	PriceCents int       `json:"price_cents"`
	CreatedAt  time.Time `json:"created_at"`
}

type Order struct {
	ID             uuid.UUID   `json:"id"`
	IdempotencyKey string      `json:"idempotency_key"`
	ProductID      uuid.UUID   `json:"product_id"`
	UserID         uuid.UUID   `json:"user_id"`
	Quantity       int         `json:"quantity"`
	Status         OrderStatus `json:"status"`
	ExpiresAt      time.Time   `json:"expires_at"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type CheckoutRequest struct {
	IdempotencyKey string    `json:"idempotency_key"`
	ProductID      uuid.UUID `json:"product_id"`
	UserID         uuid.UUID `json:"user_id"`
	Quantity       int       `json:"quantity"`
}

type CheckoutResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	OrderID string `json:"order_id,omitempty"`
}
