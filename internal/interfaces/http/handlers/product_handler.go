package handlers

import (
	"net/http"
	"strconv"
	"time"

	"paynau-backend/internal/application/services"
	"paynau-backend/internal/domain/entities"

	"github.com/gin-gonic/gin"
)

// ProductHandler maneja las peticiones HTTP para productos
type ProductHandler struct {
	productService services.ProductService
}

// NewProductHandler crea una nueva instancia del handler
func NewProductHandler(productService services.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

// CreateProduct crea un nuevo producto
// @Summary Crear producto
// @Description Crea un nuevo producto en el sistema
// @Tags productos
// @Accept json
// @Produce json
// @Param product body entities.Product true "Datos del producto"
// @Success 201 {object} entities.Product
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product entities.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	if err := h.productService.CreateProduct(c.Request.Context(), &product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, product)
}

// GetProduct obtiene un producto por ID
// @Summary Obtener producto
// @Description Obtiene un producto por su ID
// @Tags productos
// @Produce json
// @Param id path int true "ID del producto"
// @Success 200 {object} entities.Product
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/products/{id} [get]
func (h *ProductHandler) GetProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	product, err := h.productService.GetProductByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

// GetAllProducts obtiene todos los productos
// @Summary Listar productos
// @Description Obtiene todos los productos disponibles
// @Tags productos
// @Produce json
// @Success 200 {array} entities.Product
// @Failure 500 {object} map[string]string
// @Router /api/v1/products [get]
func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	products, err := h.productService.GetAllProducts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, products)
}

// UpdateProduct actualiza un producto
// @Summary Actualizar producto
// @Description Actualiza un producto existente
// @Tags productos
// @Accept json
// @Produce json
// @Param id path int true "ID del producto"
// @Param product body entities.Product true "Datos actualizados del producto"
// @Success 200 {object} entities.Product
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var product entities.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product.ID = uint(id)
	product.UpdatedAt = time.Now()

	if err := h.productService.UpdateProduct(c.Request.Context(), &product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

// DeleteProduct elimina un producto
// @Summary Eliminar producto
// @Description Elimina un producto del sistema
// @Tags productos
// @Produce json
// @Param id path int true "ID del producto"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := h.productService.DeleteProduct(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Producto eliminado correctamente"})
}

// SearchProducts busca productos por nombre
// @Summary Buscar productos
// @Description Busca productos por nombre
// @Tags productos
// @Produce json
// @Param name query string true "Nombre a buscar"
// @Success 200 {array} entities.Product
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/products/search [get]
func (h *ProductHandler) SearchProducts(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parámetro 'name' requerido"})
		return
	}

	products, err := h.productService.SearchProductsByName(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, products)
}
