package repository

import (
	"context"
	"database/sql"

	"github.com/kholiklutfi29/nourish-dispatch/internal/models"
)

type OrderItemRepository struct {
	db *sql.DB
}

func NewOrderItemRepository(db *sql.DB) *OrderItemRepository {
	return &OrderItemRepository{
		db: db,
	}
}

func (r *OrderItemRepository) CreateOrderItems(
	ctx context.Context,
	tx *sql.Tx,
	items []models.OrderItem,
) error {
	query := `
		INSERT INTO order_items (
            order_id,
            menu_id,
            menu_name,
            unit_price,
            quantity,
            subtotal
        )
        VALUES ($1, $2, $3, $4, $5, $6)
	`

	for _, item := range items {
		_, err := tx.ExecContext(
			ctx,
			query,
			item.OrderID,
			item.MenuID,
			item.MenuName,
			item.UnitPrice,
			item.Quantity,
			item.Subtotal,
		)
		return err
	}

	return nil
}