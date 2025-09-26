package services

import (
	"context"
	"errors"
	"paynau-backend/internal/application/repositories"
	"paynau-backend/internal/domain/entities"
)

// ProductService define los casos de uso para productos
type ProductService interface {
	CreateProduct(ctx context.Context, product *entities.Product) error
	GetProductByID(ctx context.Context, id uint) (*entities.Product, error)
	GetAllProducts(ctx context.Context) ([]*entities.Product, error)
	UpdateProduct(ctx context.Context, product *entities.Product) error
	DeleteProduct(ctx context.Context, id uint) error
	SearchProductsByName(ctx context.Context, name string) ([]*entities.Product, error)
}

// productService implementa ProductService
type productService struct {
	productRepo repositories.ProductRepository
}

// NewProductService crea una nueva instancia del servicio
func NewProductService(productRepo repositories.ProductRepository) ProductService {
	return &productService{
		productRepo: productRepo,
	}
}

// CreateProduct crea un nuevo producto con validaciones de negocio
func (s *productService) CreateProduct(ctx context.Context, product *entities.Product) error {
	// Validaciones de negocio
	if product.Nombre == "" {
		return errors.New("el nombre del producto es requerido")
	}
	if product.Precio <= 0 {
		return errors.New("el precio debe ser mayor a 0")
	}
	if product.Stock < 0 {
		return errors.New("el stock no puede ser negativo")
	}

	return s.productRepo.Create(ctx, product)
}

// GetProductByID obtiene un producto por su ID
func (s *productService) GetProductByID(ctx context.Context, id uint) (*entities.Product, error) {
	if id == 0 {
		return nil, errors.New("ID de producto inválido")
	}
	return s.productRepo.GetByID(ctx, id)
}

// GetAllProducts obtiene todos los productos
func (s *productService) GetAllProducts(ctx context.Context) ([]*entities.Product, error) {
	return s.productRepo.GetAll(ctx)
}

// UpdateProduct actualiza un producto existente
func (s *productService) UpdateProduct(ctx context.Context, product *entities.Product) error {
	// Validaciones de negocio
	if product.ID == 0 {
		return errors.New("ID de producto inválido")
	}
	if product.Nombre == "" {
		return errors.New("el nombre del producto es requerido")
	}
	if product.Precio <= 0 {
		return errors.New("el precio debe ser mayor a 0")
	}
	if product.Stock < 0 {
		return errors.New("el stock no puede ser negativo")
	}

	// Verificar que el producto existe
	_, err := s.productRepo.GetByID(ctx, product.ID)
	if err != nil {
		return errors.New("producto no encontrado")
	}

	return s.productRepo.Update(ctx, product)
}

// DeleteProduct elimina un producto
func (s *productService) DeleteProduct(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("ID de producto inválido")
	}

	// Verificar que el producto existe
	_, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return errors.New("producto no encontrado")
	}

	return s.productRepo.Delete(ctx, id)
}

// SearchProductsByName busca productos por nombre
func (s *productService) SearchProductsByName(ctx context.Context, name string) ([]*entities.Product, error) {
	if name == "" {
		return nil, errors.New("el nombre de búsqueda es requerido")
	}
	return s.productRepo.GetByName(ctx, name)
}
