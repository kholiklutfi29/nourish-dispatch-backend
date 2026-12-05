package models

import (
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID               uuid.UUID `json:"id"`
	CustomerID       uuid.UUID `json:"customer_id"`
	RestaurantID     uuid.UUID `json:"restaurant_id"`
	DriverID         *uuid.UUID `json:"driver_id,omitempty"`
	Status           string    `json:"status"`
	Subtotal         float64   `json:"subtotal"`
	DeliveryFee      float64   `json:"delivery_fee"`
	TotalPrice       float64   `json:"total_price"`
	DeliveryAddress  string    `json:"delivery_address"`
	DeliveryLatitude *float64  `json:"delivery_latitude,omitempty"`
	DeliveryLongitude *float64 `json:"delivery_longitude,omitempty"`
	Notes            *string   `json:"notes,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
