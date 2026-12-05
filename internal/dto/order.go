package dto

import (
	"time"

	"github.com/google/uuid"
)

type OrderResponse struct {
	ID                uuid.UUID  `json:"id"`
	CustomerID        uuid.UUID  `json:"customer_id"`
	RestaurantID      uuid.UUID  `json:"restaurant_id"`
	DriverID          *uuid.UUID `json:"driver_id,omitempty"`
	Status            string     `json:"status"`
	Subtotal          float64    `json:"subtotal"`
	DeliveryFee       float64    `json:"delivery_fee"`
	TotalPrice        float64    `json:"total_price"`
	DeliveryAddress   string     `json:"delivery_address"`
	DeliveryLatitude  *float64   `json:"delivery_latitude,omitempty"`
	DeliveryLongitude *float64   `json:"delivery_longitude,omitempty"`
	Notes             *string    `json:"notes,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type CreateOrderRequest struct {
	RestaurantID      uuid.UUID `json:"restaurant_id" binding:"required"`
	DeliveryAddress   string    `json:"delivery_address" binding:"required"`
	DeliveryLatitude  *float64  `json:"delivery_latitude"`
	DeliveryLongitude *float64  `json:"delivery_longitude"`
	Notes             *string   `json:"notes"`
}

type CreateOrderResponse struct {
    OrderID uuid.UUID `json:"order_id"`
}

type GetMyOrdersResponse struct {
    Orders []OrderResponse `json:"orders"`
    Page   int             `json:"page"`
    Limit  int             `json:"limit"`
    HasMore bool           `json:"has_more"`
}

type CheckoutRequest struct {
    DeliveryAddress   string  `json:"delivery_address"`
    DeliveryLatitude  *float64 `json:"delivery_latitude"`
    DeliveryLongitude *float64 `json:"delivery_longitude"`
    Notes             *string  `json:"notes"`
}

type GetOrdersPage struct {
	Page  int `json:"page" binding:"required,min=1"`
	Limit int `json:"limit" binding:"required,min=1,max=100"`
}

type UpdateOrderStatusRequest struct {
    Status string `json:"status"`
}