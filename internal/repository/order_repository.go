package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/kholiklutfi29/nourish-dispatch/internal/models"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) CreateOrder(
	ctx context.Context,
	tx *sql.Tx,
	order *models.Order,
) error {
	query := `
        INSERT INTO orders (
            customer_id,
            restaurant_id,
            subtotal,
            delivery_fee,
            total_price,
            delivery_address,
            delivery_latitude,
            delivery_longitude,
            notes
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING
            id,
            status,
            created_at,
            updated_at
    `

    err := tx.QueryRowContext(
        ctx,
        query,
        order.CustomerID,
        order.RestaurantID,
        order.Subtotal,
        order.DeliveryFee,
        order.TotalPrice,
        order.DeliveryAddress,
        order.DeliveryLatitude,
        order.DeliveryLongitude,
        order.Notes,
    ).Scan(
        &order.ID,
        &order.Status,
        &order.CreatedAt,
        &order.UpdatedAt,
    )


	if err != nil {
		return err
	}

	return  nil
}

func (r *OrderRepository) GetOrderByID(
	ctx context.Context,
	orderID uuid.UUID,
) (*models.Order, error) {
	query := `
		SELECT
            id,
            customer_id,
            restaurant_id,
            driver_id,
            status,
            subtotal,
            delivery_fee,
            total_price,
            delivery_address,
            delivery_latitude,
            delivery_longitude,
            notes,
            created_at,
            updated_at
        FROM orders
        WHERE id = $1
	`
	var order models.Order

	err := r.db.QueryRowContext(
        ctx,
        query,
        orderID,
    ).Scan(
        &order.ID,
        &order.CustomerID,
        &order.RestaurantID,
        &order.DriverID,
        &order.Status,
        &order.Subtotal,
        &order.DeliveryFee,
        &order.TotalPrice,
        &order.DeliveryAddress,
        &order.DeliveryLatitude,
        &order.DeliveryLongitude,
        &order.Notes,
        &order.CreatedAt,
        &order.UpdatedAt,
    )

    if err != nil {
        return nil, err
    }

    return &order, nil
}

func (r *OrderRepository) GetMyOrders(
	ctx context.Context,
    customerID uuid.UUID,
    limit int,
    offset int,
) ([]models.Order, error) {
	query := `
        SELECT
            id,
            customer_id,
            restaurant_id,
            driver_id,
            status,
            subtotal,
            delivery_fee,
            total_price,
            delivery_address,
            delivery_latitude,
            delivery_longitude,
            notes,
            created_at,
            updated_at
        FROM orders
        WHERE customer_id = $1
        ORDER BY created_at DESC
        LIMIT $2 OFFSET $3
    `

    rows, err := r.db.QueryContext(
        ctx,
        query,
        customerID,
        limit,
        offset,
    )

    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var orders []models.Order

    for rows.Next() {
        var order models.Order

        err := rows.Scan(
            &order.ID,
            &order.CustomerID,
            &order.RestaurantID,
            &order.DriverID,
            &order.Status,
            &order.Subtotal,
            &order.DeliveryFee,
            &order.TotalPrice,
            &order.DeliveryAddress,
            &order.DeliveryLatitude,
            &order.DeliveryLongitude,
            &order.Notes,
            &order.CreatedAt,
            &order.UpdatedAt,
        )

        if err != nil {
            return nil, err
        }

        orders = append(orders, order)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return orders, nil
}

func (r *OrderRepository) UpdateOrderStatus(
    ctx context.Context,
    orderID uuid.UUID,
    status string,
) (*models.Order, error) {
    query := `
        UPDATE orders
        SET
            status = $1,
            updated_at = NOW()
        WHERE id = $2
        RETURNING
            id,
            status,
            updated_at
    `

    var order models.Order

    err := r.db.QueryRowContext(
        ctx,
        query,
        status,
        orderID,
    ).Scan(
        &order.ID,
        &order.Status,
        &order.UpdatedAt,
    )

    if err != nil {
        return nil, err
    }

    return &order, nil
}