package routes

import (
	"paynau-backend/internal/interfaces/http/handlers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configura todas las rutas de la aplicación
func SetupRoutes(router *gin.Engine, productHandler *handlers.ProductHandler, orderHandler *handlers.OrderHandler) {
	// Grupo de rutas para la API v1
	v1 := router.Group("/api/v1")
	{
		// Rutas para productos
		products := v1.Group("/products")
		{
			products.POST("", productHandler.CreateProduct)
			products.GET("", productHandler.GetAllProducts)
			products.GET("/:id", productHandler.GetProduct)
			products.PUT("/:id", productHandler.UpdateProduct)
			products.DELETE("/:id", productHandler.DeleteProduct)
			products.GET("/search", productHandler.SearchProducts)
		}

		// Rutas para órdenes
		orders := v1.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("", orderHandler.GetAllOrders)
			orders.GET("/:id", orderHandler.GetOrder)
			orders.PUT("/:id", orderHandler.UpdateOrder)
			orders.DELETE("/:id", orderHandler.DeleteOrder)
			orders.GET("/product/:productId", orderHandler.GetOrdersByProduct)
			orders.GET("/date-range", orderHandler.GetOrdersByDateRange)
		}
	}

	// Endpoint de salud
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "API funcionando correctamente",
		})
	})
}
