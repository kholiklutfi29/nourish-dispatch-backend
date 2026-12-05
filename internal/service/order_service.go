package service

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/kholiklutfi29/nourish-dispatch/internal/apperrors"
	"github.com/kholiklutfi29/nourish-dispatch/internal/dto"
	"github.com/kholiklutfi29/nourish-dispatch/internal/helper"
	"github.com/kholiklutfi29/nourish-dispatch/internal/models"
	"github.com/kholiklutfi29/nourish-dispatch/internal/repository"
)

type OrderService struct {
	db                  *sql.DB
	orderRepository     *repository.OrderRepository
	cartRepository      *repository.CartRepository
	cartItemRepository  *repository.CartItemRepository
	menuRepository      *repository.MenuRepository
	orderItemRepository *repository.OrderItemRepository
}

func NewOrderService(
	db *sql.DB,
	orderRepository *repository.OrderRepository,
	cartRepository *repository.CartRepository,
	cartItemRepository *repository.CartItemRepository,
	menuRepository *repository.MenuRepository,
	orderItemRepository *repository.OrderItemRepository,
) *OrderService {
	return &OrderService{
		db:                  db,
		orderRepository:     orderRepository,
		cartRepository:      cartRepository,
		cartItemRepository:  cartItemRepository,
		menuRepository:      menuRepository,
		orderItemRepository: orderItemRepository,
	}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	customerID uuid.UUID,
	req dto.CheckoutRequest,
) (*dto.OrderResponse, error) {

	// 1. get cart
	cart, err := s.cartRepository.GetCartByCustomerID(
		ctx, customerID,
	)
	if err != nil {
		log.Printf(
			"[ERROR] OrderService.GetMyOrders: failed to get cart %s: %v",
			customerID,
			err,
		)
		return nil, apperrors.ErrInternal
	}

	// 2. Get cart items
	cartItems, err := s.cartItemRepository.GetCartItemsByID(
		ctx, cart.ID,
	)
	if err != nil {
		log.Printf(
			"[ERROR] OrderService.GetMyOrders: failed to get cart items %s: %v",
			customerID,
			err,
		)
		return nil, apperrors.ErrInternal
	}

	// 3. Validate cart items
	if len(cartItems) == 0 {
		return nil, apperrors.ErrCartEmpty
	}

	// 4. Extract menu IDs
	menuIDs := make([]uuid.UUID, 0, len(cartItems))

	for _, item := range cartItems {
		menuIDs = append(menuIDs, item.MenuID)
	}

	// 5. begin transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("failed to begin transaction: %v", err)
		return nil, err
	}

	defer tx.Rollback()

	// 6. Get Menus
	menus, err := s.menuRepository.GetMenuByIDs(
		ctx, tx, menuIDs,
	)
	if err != nil {
		log.Printf("failed to get menus: %v", err)
		return nil, err
	}

	// 7. Validate menu
	if len(menus) != len(cartItems) {
		return nil, apperrors.ErrMenuNotFound
	}

	// 8. Create menu lookup
	menuMap := make(map[uuid.UUID]models.Menu, len(menus))

	for _, menu := range menus {

		if menu.RestaurantID != cart.RestaurantID {
			return nil, apperrors.ErrInvalidMenu
		}

		if !menu.IsAvailable {
			return nil, apperrors.ErrMenuUnavailable
		}

		menuMap[menu.ID] = menu
	}

	// 9. calculate subtotal
	var subtotal float64

	for _, item := range cartItems {
		menu, exist := menuMap[item.MenuID]
		if !exist {
			return nil, apperrors.ErrMenuNotFound
		}

		subtotal += menu.Price * float64(item.Quantity)
	}

	deliveryFee := float64(10000)
	totalPrice := subtotal + deliveryFee

	// 9. Create order
	order := &models.Order{
		CustomerID:        customerID,
		RestaurantID:      cart.RestaurantID,
		Subtotal:          subtotal,
		DeliveryFee:       deliveryFee,
		TotalPrice:        totalPrice,
		DeliveryAddress:   req.DeliveryAddress,
		DeliveryLatitude:  req.DeliveryLatitude,
		DeliveryLongitude: req.DeliveryLongitude,
		Notes:             req.Notes,
	}

	if err := s.orderRepository.CreateOrder(ctx, tx, order); err != nil {
		log.Printf("failed to create order: %v", err)
		return nil, err
	}

	// 10. Convert cart items to order items
	orderItems := make([]models.OrderItem, 0, len(cartItems))

	for _, item := range cartItems {
		menu := menuMap[item.MenuID]

		orderItems = append(orderItems, models.OrderItem{
			OrderID:   order.ID,
			MenuID:    menu.ID,
			MenuName:  menu.Name,
			UnitPrice: menu.Price,
			Quantity:  item.Quantity,
			Subtotal:  menu.Price * float64(item.Quantity),
		})
	}

	// map models to dto
	response := &dto.OrderResponse{
		ID:                order.ID,
		CustomerID:        order.CustomerID,
		RestaurantID:      order.RestaurantID,
		DriverID:          order.DriverID,
		Status:            order.Status,
		Subtotal:          order.Subtotal,
		DeliveryFee:       order.DeliveryFee,
		TotalPrice:        order.TotalPrice,
		DeliveryAddress:   order.DeliveryAddress,
		DeliveryLatitude:  order.DeliveryLatitude,
		DeliveryLongitude: order.DeliveryLongitude,
		Notes:             order.Notes,
		CreatedAt:         order.CreatedAt,
		UpdatedAt:         order.UpdatedAt,
	}

	// 11. Create order items
	if err := s.orderItemRepository.CreateOrderItems(ctx, tx, orderItems); err != nil {
		log.Printf("failed to create order items: %v", err)
		return nil, err
	}

	// 12. Clear cart
	if err := s.cartItemRepository.ClearCartItemsCheckout(ctx, tx, cart.ID); err != nil {
		log.Printf("failed to clear cart: %v", err)
		return nil, err
	}

	// 13. Commit transaction
	if err := tx.Commit(); err != nil {
		log.Printf("failed to commit transaction: %v", err)
		return nil, err
	}

	return response, nil
}

func (s *OrderService) GetMyOrders(
	ctx context.Context,
	customerID uuid.UUID,
	page int,
	limit int,
) ([]dto.OrderResponse, error) {
	if page < 1 || limit < 1 {
		return nil, apperrors.ErrInternal
	}

	offset := (page - 1) * limit

	orders, err := s.orderRepository.GetMyOrders(
		ctx, customerID, limit, offset,
	)
	if err != nil {
		log.Printf(
			"[ERROR] OrderService.GetMyOrders: failed to get orders for customer %s: %v",
			customerID,
			err,
		)
		return nil, apperrors.ErrInternal
	}

	responses := make([]dto.OrderResponse, 0, len(orders))

	for _, order := range orders {
		responses = append(responses, dto.OrderResponse{
			ID:                order.ID,
			RestaurantID:      order.RestaurantID,
			DriverID:          order.DriverID,
			Status:            order.Status,
			Subtotal:          order.Subtotal,
			DeliveryFee:       order.DeliveryFee,
			TotalPrice:        order.TotalPrice,
			DeliveryAddress:   order.DeliveryAddress,
			DeliveryLatitude:  order.DeliveryLatitude,
			DeliveryLongitude: order.DeliveryLongitude,
			Notes:             order.Notes,
			CreatedAt:         order.CreatedAt,
			UpdatedAt:         order.UpdatedAt,
		})
	}

	return responses, nil
}

func (s *OrderService) GetOrderByID(
	ctx context.Context,
	orderID uuid.UUID,
) (*dto.OrderResponse, error) {
	// call repository
	order, err := s.orderRepository.GetOrderByID(
		ctx, orderID,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.ErrOrderNotFound
		}

		log.Printf("[ERROR] OrderService.GetOrderByID: failed to fetch order detail: %v", err)
		return nil, apperrors.ErrInternal
	}

	// map model to response
	response := &dto.OrderResponse{
		ID: order.ID,
		CustomerID: order.CustomerID,
		RestaurantID: order.RestaurantID,
		DriverID: order.DriverID,
		Status: order.Status,
		Subtotal: order.Subtotal,
		DeliveryFee: order.DeliveryFee,
		TotalPrice: order.TotalPrice,
		DeliveryAddress: order.DeliveryAddress,
		DeliveryLatitude: order.DeliveryLatitude,
		DeliveryLongitude: order.DeliveryLongitude,
		Notes: order.Notes,
		CreatedAt: order.CreatedAt,
		UpdatedAt: order.UpdatedAt,
	}

	return response, nil
}

func (s *OrderService) UpdateOrderStatus(
    ctx context.Context,
    orderID uuid.UUID,
    status string,
) (*dto.OrderResponse, error) {
    if !helper.IsValidOrderStatus(status) {
        log.Printf("[WARN] OrderService.UpdateOrderStatus: invalid order status: %s", status)
        return nil, apperrors.ErrInvalidOrderStatus
    }

	// call repository
    order, err := s.orderRepository.UpdateOrderStatus(ctx, orderID, status)
    if err != nil {
        log.Printf("[ERROR] OrderService.UpdateOrderStatus: failed to update order status: %v", err)
        return nil,apperrors.ErrInternal
    }

    return &dto.OrderResponse{
        ID:                order.ID,
        CustomerID:        order.CustomerID,
        RestaurantID:      order.RestaurantID,
        DriverID:          order.DriverID,
        Status:            order.Status,
        Subtotal:          order.Subtotal,
        DeliveryFee:       order.DeliveryFee,
        TotalPrice:        order.TotalPrice,
        DeliveryAddress:   order.DeliveryAddress,
        DeliveryLatitude:  order.DeliveryLatitude,
        DeliveryLongitude: order.DeliveryLongitude,
        Notes:             order.Notes,
        CreatedAt:         order.CreatedAt,
        UpdatedAt:         order.UpdatedAt,
    }, nil
}

