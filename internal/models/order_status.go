package models


const (
    OrderStatusPendingPayment     = "PENDING_PAYMENT"
    OrderStatusPaid               = "PAID"
    OrderStatusRestaurantAccepted = "RESTAURANT_ACCEPTED"
    OrderStatusPreparing          = "PREPARING"
    OrderStatusReadyForPickup     = "READY_FOR_PICKUP"
    OrderStatusDriverAssigned     = "DRIVER_ASSIGNED"
    OrderStatusPickedUp           = "PICKED_UP"
    OrderStatusOnTheWay           = "ON_THE_WAY"
    OrderStatusDelivered          = "DELIVERED"
    OrderStatusCancelled          = "CANCELLED"
)