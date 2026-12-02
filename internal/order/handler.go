package order

import (
	"net/http"
	"order-service/internal/apierrors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OrderHandler struct {
	service *OrderService
}

func NewOrderHandler(service *OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

func (h *OrderHandler) RegisterRoutes(router *gin.RouterGroup) {
	orders := router.Group("/orders")

	orders.GET("", h.FindAll)
	orders.GET("/:id", h.FindByID)
	orders.POST("", h.Create)
	orders.PUT("/:id", h.Update)
	orders.DELETE("/:id", h.Delete)
}

func (h *OrderHandler) FindAll(c *gin.Context) {
	orders, err := h.service.FindAll(c.Request.Context())
	if err != nil {
		c.Error(apierrors.Internal().WithCause(err))
		return
	}

	c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) FindByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Error(apierrors.BadRequest("invalid order id", nil))
		return
	}

	order, err := h.service.FindByID(c, id)
	if err != nil {
		c.Error(toAPIError(err))
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req CreateOrderRequest

	if err := c.ShouldBind(&req); err != nil {
		c.Error(apierrors.BadRequest("invalid request body", nil))
		return
	}

	order, err := h.service.Create(c, req)
	if err != nil {
		c.Error(toAPIError(err))
		return
	}

	c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Error(apierrors.BadRequest("invalid order id", nil))
		return
	}

	var req UpdateOrderRequest

	if err := c.ShouldBind(&req); err != nil {
		c.Error(apierrors.BadRequest("invalid request body", nil))
		return
	}

	order, err := h.service.Update(c, id, req)
	if err != nil {
		c.Error(toAPIError(err))
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Error(apierrors.BadRequest("invalid order id", nil))
		return
	}

	if err := h.service.Delete(c, id); err != nil {
		c.Error(toAPIError(err))
		return
	}

	c.Status(http.StatusNoContent)
}
