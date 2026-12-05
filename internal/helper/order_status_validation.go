package helper

import "github.com/kholiklutfi29/nourish-dispatch/internal/models"

func IsValidOrderStatus(status string) bool {
	switch status {
	case models.OrderStatusPendingPayment,
		models.OrderStatusPaid,
		models.OrderStatusRestaurantAccepted,
		models.OrderStatusPreparing,
		models.OrderStatusReadyForPickup,
		models.OrderStatusDriverAssigned,
		models.OrderStatusPickedUp,
		models.OrderStatusOnTheWay,
		models.OrderStatusDelivered,
		models.OrderStatusCancelled:
		return true
	default:
		return false
	}
}