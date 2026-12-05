package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kholiklutfi29/nourish-dispatch/internal/dto"
	"github.com/kholiklutfi29/nourish-dispatch/internal/helper"
	"github.com/kholiklutfi29/nourish-dispatch/internal/response"
	"github.com/kholiklutfi29/nourish-dispatch/internal/service"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(
	orderService *service.OrderService,
) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {

	var req dto.CheckoutRequest

	// get customer id
	customerID, err := helper.JWTIdGetter(c)
	if err != nil {
		return
	}

	// bind request body
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(
			c, "Invalid request body",
		)
		return
	}

	// call service
	result, err := h.orderService.CreateOrder(
		c.Request.Context(),
		customerID,
		req,
	)

	if err != nil {
		response.InternalServerError(
			c, "Failed to create order",
		)
		return
	}

	response.Success(
		c,
		http.StatusCreated,
		"Created order successfully",
		result,
	)
}

func (h *OrderHandler) GetMyOrders(c *gin.Context) {

	var req dto.GetOrdersPage

	// get customer id
	customerID, err := helper.JWTIdGetter(c)
	if err != nil {
		return
	}

	// bind request body
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(
			c, "Invalid request body",
		)
		return
	}

	// call service
	result, err := h.orderService.GetMyOrders(
		c.Request.Context(),
		customerID,
		req.Page,
		req.Limit,
	)

	if err != nil {
		response.InternalServerError(
			c, "Failed to get orders",
		)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Order fetched successfully",
		result,
	)
}

func (h *OrderHandler) GetOrderByID(c *gin.Context) {

	// get order id from path param
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid order ID")
		return
	}

	// call service
	result, err := h.orderService.GetOrderByID(
		c.Request.Context(),
		orderID,
	)

	if err != nil {
		response.InternalServerError(c, "Failed to get order")
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Order fetched successfully",
		result,
	)
}

func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {

	var req dto.UpdateOrderStatusRequest

	// get order id from path param
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid order ID")
		return
	}

	// bind request body
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(
			c, "Invalid request body",
		)
		return
	}

	// call service
	result, err := h.orderService.UpdateOrderStatus(
		c.Request.Context(),
		orderID,
		req.Status,
	)

	if err != nil {
		response.InternalServerError(c, "Failed to update order status")
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Order status updated successfully",
		result,
	)
}



