package handlers

import (
	"net/http"
	"strconv"
	"time"

	"paynau-backend/internal/application/services"
	"paynau-backend/internal/domain/entities"

	"github.com/gin-gonic/gin"
)

// OrderHandler maneja las peticiones HTTP para órdenes
type OrderHandler struct {
	orderService services.OrderService
}

// NewOrderHandler crea una nueva instancia del handler
func NewOrderHandler(orderService services.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

// CreateOrder crea una nueva orden
// @Summary Crear orden
// @Description Crea una nueva orden verificando stock y descontando inventario de forma segura
// @Tags ordenes
// @Accept json
// @Produce json
// @Param order body entities.Order true "Datos de la orden"
// @Success 201 {object} entities.Order
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var order entities.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.orderService.CreateOrder(c.Request.Context(), &order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

// GetOrder obtiene una orden por ID
// @Summary Obtener orden
// @Description Obtiene una orden por su ID
// @Tags ordenes
// @Produce json
// @Param id path int true "ID de la orden"
// @Success 200 {object} entities.Order
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/orders/{id} [get]
func (h *OrderHandler) GetOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	order, err := h.orderService.GetOrderByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, order)
}

// GetAllOrders obtiene todas las órdenes
// @Summary Listar órdenes
// @Description Obtiene todas las órdenes del sistema
// @Tags ordenes
// @Produce json
// @Success 200 {array} entities.Order
// @Failure 500 {object} map[string]string
// @Router /api/v1/orders [get]
func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	orders, err := h.orderService.GetAllOrders(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// GetOrdersByProduct obtiene órdenes por ID de producto
// @Summary Órdenes por producto
// @Description Obtiene todas las órdenes de un producto específico
// @Tags ordenes
// @Produce json
// @Param productId path int true "ID del producto"
// @Success 200 {array} entities.Order
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/orders/product/{productId} [get]
func (h *OrderHandler) GetOrdersByProduct(c *gin.Context) {
	productIDStr := c.Param("productId")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de producto inválido"})
		return
	}

	orders, err := h.orderService.GetOrdersByProductID(c.Request.Context(), uint(productID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// GetOrdersByDateRange obtiene órdenes por rango de fechas
// @Summary Órdenes por rango de fechas
// @Description Obtiene órdenes filtradas por rango de fechas
// @Tags ordenes
// @Produce json
// @Param start_date query string true "Fecha de inicio (formato: 2006-01-02)"
// @Param end_date query string true "Fecha de fin (formato: 2006-01-02)"
// @Success 200 {array} entities.Order
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/orders/date-range [get]
func (h *OrderHandler) GetOrdersByDateRange(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parámetros 'start_date' y 'end_date' requeridos (formato: 2006-01-02)"})
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de fecha inválido para start_date"})
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de fecha inválido para end_date"})
		return
	}

	// Ajustar end_date para incluir todo el día
	endDate = endDate.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	orders, err := h.orderService.GetOrdersByDateRange(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// UpdateOrder actualiza una orden
// @Summary Actualizar orden
// @Description Actualiza una orden existente con manejo seguro de stock
// @Tags ordenes
// @Accept json
// @Produce json
// @Param id path int true "ID de la orden"
// @Param order body entities.Order true "Datos actualizados de la orden"
// @Success 200 {object} entities.Order
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/orders/{id} [put]
func (h *OrderHandler) UpdateOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var order entities.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order.ID = uint(id)
	order.UpdatedAt = time.Now()

	if err := h.orderService.UpdateOrder(c.Request.Context(), &order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, order)
}

// DeleteOrder elimina una orden
// @Summary Eliminar orden
// @Description Elimina una orden y restaura el stock del producto
// @Tags ordenes
// @Produce json
// @Param id path int true "ID de la orden"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/orders/{id} [delete]
func (h *OrderHandler) DeleteOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := h.orderService.DeleteOrder(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Orden eliminada correctamente"})
}
