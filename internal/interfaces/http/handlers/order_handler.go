package handlers

import (
	"net/http"
	"strconv"
	"time"

	"paynau-backend/internal/application/repositories"
	"paynau-backend/internal/domain/entities"

	"github.com/gin-gonic/gin"
)

// OrderHandler maneja las peticiones HTTP para órdenes
type OrderHandler struct {
	orderRepo   repositories.OrderRepository
	productRepo repositories.ProductRepository
}

// NewOrderHandler crea una nueva instancia del handler
func NewOrderHandler(orderRepo repositories.OrderRepository, productRepo repositories.ProductRepository) *OrderHandler {
	return &OrderHandler{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// CreateOrder crea una nueva orden
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var order entities.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verificar que el producto existe
	product, err := h.productRepo.GetByID(c.Request.Context(), order.IDProducto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Producto no encontrado"})
		return
	}

	// Verificar stock disponible
	if product.Stock < order.Cantidad {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stock insuficiente"})
		return
	}

	// Calcular total
	order.Total = product.Precio * float64(order.Cantidad)
	order.Fecha = time.Now()
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	if err := h.orderRepo.Create(c.Request.Context(), &order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear orden"})
		return
	}

	// Actualizar stock del producto
	newStock := product.Stock - order.Cantidad
	if err := h.productRepo.UpdateStock(c.Request.Context(), product.ID, newStock); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar stock"})
		return
	}

	c.JSON(http.StatusCreated, order)
}

// GetOrder obtiene una orden por ID
func (h *OrderHandler) GetOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	order, err := h.orderRepo.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Orden no encontrada"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// GetAllOrders obtiene todas las órdenes
func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	orders, err := h.orderRepo.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener órdenes"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// GetOrdersByProduct obtiene órdenes por ID de producto
func (h *OrderHandler) GetOrdersByProduct(c *gin.Context) {
	productIDStr := c.Param("productId")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de producto inválido"})
		return
	}

	orders, err := h.orderRepo.GetByProductID(c.Request.Context(), uint(productID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener órdenes"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// GetOrdersByDateRange obtiene órdenes por rango de fechas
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

	orders, err := h.orderRepo.GetByDateRange(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener órdenes"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// UpdateOrder actualiza una orden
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

	if err := h.orderRepo.Update(c.Request.Context(), &order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar orden"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// DeleteOrder elimina una orden
func (h *OrderHandler) DeleteOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := h.orderRepo.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al eliminar orden"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Orden eliminada correctamente"})
}
