package container

import (
	"paynau-backend/internal/application/repositories"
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

	// Handlers
	ProductHandler *handlers.ProductHandler
	OrderHandler   *handlers.OrderHandler
}

// NewContainer crea una nueva instancia del contenedor con todas las dependencias
func NewContainer(db *gorm.DB) *Container {
	// Crear repositorios
	productRepo := infraRepos.NewGormProductRepository(db)
	orderRepo := infraRepos.NewGormOrderRepository(db)

	// Crear handlers
	productHandler := handlers.NewProductHandler(productRepo)
	orderHandler := handlers.NewOrderHandler(orderRepo, productRepo)

	return &Container{
		DB:             db,
		ProductRepo:    productRepo,
		OrderRepo:      orderRepo,
		ProductHandler: productHandler,
		OrderHandler:   orderHandler,
	}
}
