package container

import (
	"paynau-backend/internal/application/repositories"
	"paynau-backend/internal/application/services"
	infraRepos "paynau-backend/internal/infrastructure/repositories"
	"paynau-backend/internal/interfaces/http/handlers"

	"gorm.io/gorm"
)

// Container contiene todas las dependencias de la aplicación
type Container struct {
	DB *gorm.DB

	// Repositories
	ProductRepo repositories.ProductRepository
	OrderRepo   repositories.OrderRepository

	// Services
	ProductService services.ProductService
	OrderService   services.OrderService

	// Handlers
	ProductHandler *handlers.ProductHandler
	OrderHandler   *handlers.OrderHandler
}

// NewContainer crea una nueva instancia del contenedor con todas las dependencias
func NewContainer(db *gorm.DB) *Container {
	// Crear repositorios
	productRepo := infraRepos.NewGormProductRepository(db)
	orderRepo := infraRepos.NewGormOrderRepository(db)

	// Crear servicios
	productService := services.NewProductService(productRepo)
	orderService := services.NewOrderService(orderRepo, productRepo, db)

	// Crear handlers
	productHandler := handlers.NewProductHandler(productService)
	orderHandler := handlers.NewOrderHandler(orderService)

	return &Container{
		DB:             db,
		ProductRepo:    productRepo,
		OrderRepo:      orderRepo,
		ProductService: productService,
		OrderService:   orderService,
		ProductHandler: productHandler,
		OrderHandler:   orderHandler,
	}
}
