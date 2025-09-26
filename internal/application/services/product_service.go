package services

import (
	"context"

	"paynau-backend/internal/application/repositories"
	"paynau-backend/internal/domain/entities"
	"paynau-backend/internal/domain/errors"
	"paynau-backend/internal/domain/validation"

	"gorm.io/gorm"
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
	// Validar datos del producto
	if validationErrors := validation.ValidateProduct(product); validation.HasValidationErrors(validationErrors) {
		// Retornar el primer error de validación
		return validationErrors[0]
	}

	// Intentar crear el producto
	if err := s.productRepo.Create(ctx, product); err != nil {
		return errors.NewInternalError("Error al crear producto", err.Error())
	}

	return nil
}

// GetProductByID obtiene un producto por su ID
func (s *productService) GetProductByID(ctx context.Context, id uint) (*entities.Product, error) {
	// Validar ID
	if err := validation.ValidateID(id, "producto"); err != nil {
		return nil, err
	}

	// Buscar producto
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("Producto")
		}
		return nil, errors.NewInternalError("Error al obtener producto", err.Error())
	}

	return product, nil
}

// GetAllProducts obtiene todos los productos
func (s *productService) GetAllProducts(ctx context.Context) ([]*entities.Product, error) {
	products, err := s.productRepo.GetAll(ctx)
	if err != nil {
		return nil, errors.NewInternalError("Error al obtener productos", err.Error())
	}

	return products, nil
}

// UpdateProduct actualiza un producto existente
func (s *productService) UpdateProduct(ctx context.Context, product *entities.Product) error {
	// Validar datos del producto para actualización
	if validationErrors := validation.ValidateProductUpdate(product); validation.HasValidationErrors(validationErrors) {
		// Retornar el primer error de validación
		return validationErrors[0]
	}

	// Verificar que el producto existe
	_, err := s.productRepo.GetByID(ctx, product.ID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewNotFoundError("Producto")
		}
		return errors.NewInternalError("Error al verificar producto", err.Error())
	}

	// Actualizar producto
	if err := s.productRepo.Update(ctx, product); err != nil {
		return errors.NewInternalError("Error al actualizar producto", err.Error())
	}

	return nil
}

// DeleteProduct elimina un producto
func (s *productService) DeleteProduct(ctx context.Context, id uint) error {
	// Validar ID
	if err := validation.ValidateID(id, "producto"); err != nil {
		return err
	}

	// Verificar que el producto existe
	_, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewNotFoundError("Producto")
		}
		return errors.NewInternalError("Error al verificar producto", err.Error())
	}

	// Eliminar producto
	if err := s.productRepo.Delete(ctx, id); err != nil {
		return errors.NewInternalError("Error al eliminar producto", err.Error())
	}

	return nil
}

// SearchProductsByName busca productos por nombre
func (s *productService) SearchProductsByName(ctx context.Context, name string) ([]*entities.Product, error) {
	// Validar consulta de búsqueda
	if err := validation.ValidateSearchQuery(name); err != nil {
		return nil, err
	}

	// Buscar productos
	products, err := s.productRepo.GetByName(ctx, name)
	if err != nil {
		return nil, errors.NewInternalError("Error al buscar productos", err.Error())
	}

	return products, nil
}
