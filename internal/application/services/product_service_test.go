package services

import (
	"context"
	"testing"
	"time"

	"paynau-backend/internal/application/repositories/mocks"
	"paynau-backend/internal/domain/entities"
	"paynau-backend/internal/domain/errors"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

func TestProductService_CreateProduct_Success(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	product := &entities.Product{
		Nombre:      "Laptop Gaming",
		Descripcion: "Laptop para gaming de alta gama",
		Precio:      1500.00,
		Stock:       10,
	}

	mockRepo.On("Create", mock.Anything, product).Return(nil)

	// Act
	err := service.CreateProduct(context.Background(), product)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestProductService_CreateProduct_ValidationError_EmptyName(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	product := &entities.Product{
		Nombre:      "", // Nombre vacío - debe fallar validación
		Descripcion: "Descripción válida",
		Precio:      1500.00,
		Stock:       10,
	}

	// Act
	err := service.CreateProduct(context.Background(), product)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeValidation, appErr.Type)
	assert.Contains(t, appErr.Message, "nombre del producto es requerido")

	// No debe llamar al repositorio si falla la validación
	mockRepo.AssertNotCalled(t, "Create")
}

func TestProductService_CreateProduct_ValidationError_InvalidPrice(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	product := &entities.Product{
		Nombre:      "Producto válido",
		Descripcion: "Descripción válida",
		Precio:      -100.00, // Precio negativo - debe fallar validación
		Stock:       10,
	}

	// Act
	err := service.CreateProduct(context.Background(), product)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeValidation, appErr.Type)
	assert.Contains(t, appErr.Message, "precio debe ser mayor a 0")

	mockRepo.AssertNotCalled(t, "Create")
}

func TestProductService_CreateProduct_ValidationError_NegativeStock(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	product := &entities.Product{
		Nombre:      "Producto válido",
		Descripcion: "Descripción válida",
		Precio:      100.00,
		Stock:       -5, // Stock negativo - debe fallar validación
	}

	// Act
	err := service.CreateProduct(context.Background(), product)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeValidation, appErr.Type)
	assert.Contains(t, appErr.Message, "stock no puede ser negativo")

	mockRepo.AssertNotCalled(t, "Create")
}

func TestProductService_CreateProduct_RepositoryError(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	product := &entities.Product{
		Nombre:      "Laptop Gaming",
		Descripcion: "Laptop para gaming de alta gama",
		Precio:      1500.00,
		Stock:       10,
	}

	repositoryError := gorm.ErrInvalidDB
	mockRepo.On("Create", mock.Anything, product).Return(repositoryError)

	// Act
	err := service.CreateProduct(context.Background(), product)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeInternal, appErr.Type)
	assert.Contains(t, appErr.Message, "Error al crear producto")

	mockRepo.AssertExpectations(t)
}

func TestProductService_GetProductByID_Success(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	expectedProduct := &entities.Product{
		ID:          1,
		Nombre:      "Laptop Gaming",
		Descripcion: "Laptop para gaming de alta gama",
		Precio:      1500.00,
		Stock:       10,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockRepo.On("GetByID", mock.Anything, uint(1)).Return(expectedProduct, nil)

	// Act
	product, err := service.GetProductByID(context.Background(), 1)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedProduct, product)
	mockRepo.AssertExpectations(t)
}

func TestProductService_GetProductByID_InvalidID(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	// Act
	product, err := service.GetProductByID(context.Background(), 0)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, product)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeValidation, appErr.Type)
	assert.Contains(t, appErr.Message, "ID inválido")

	mockRepo.AssertNotCalled(t, "GetByID")
}

func TestProductService_GetProductByID_NotFound(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	mockRepo.On("GetByID", mock.Anything, uint(999)).Return(nil, gorm.ErrRecordNotFound)

	// Act
	product, err := service.GetProductByID(context.Background(), 999)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, product)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeNotFound, appErr.Type)
	assert.Contains(t, appErr.Message, "Producto no encontrado")

	mockRepo.AssertExpectations(t)
}

func TestProductService_GetAllProducts_Success(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	expectedProducts := []*entities.Product{
		{
			ID:     1,
			Nombre: "Laptop Gaming",
			Precio: 1500.00,
			Stock:  10,
		},
		{
			ID:     2,
			Nombre: "Mouse Gaming",
			Precio: 50.00,
			Stock:  25,
		},
	}

	mockRepo.On("GetAll", mock.Anything).Return(expectedProducts, nil)

	// Act
	products, err := service.GetAllProducts(context.Background())

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedProducts, products)
	assert.Len(t, products, 2)
	mockRepo.AssertExpectations(t)
}

func TestProductService_UpdateProduct_Success(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	existingProduct := &entities.Product{
		ID:          1,
		Nombre:      "Laptop Gaming",
		Descripcion: "Laptop para gaming de alta gama",
		Precio:      1500.00,
		Stock:       10,
	}

	updatedProduct := &entities.Product{
		ID:          1,
		Nombre:      "Laptop Gaming Pro",
		Descripcion: "Laptop para gaming profesional",
		Precio:      1800.00,
		Stock:       8,
	}

	mockRepo.On("GetByID", mock.Anything, uint(1)).Return(existingProduct, nil)
	mockRepo.On("Update", mock.Anything, updatedProduct).Return(nil)

	// Act
	err := service.UpdateProduct(context.Background(), updatedProduct)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestProductService_UpdateProduct_NotFound(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	product := &entities.Product{
		ID:          999,
		Nombre:      "Producto inexistente",
		Descripcion: "Descripción",
		Precio:      100.00,
		Stock:       5,
	}

	mockRepo.On("GetByID", mock.Anything, uint(999)).Return(nil, gorm.ErrRecordNotFound)

	// Act
	err := service.UpdateProduct(context.Background(), product)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeNotFound, appErr.Type)
	assert.Contains(t, appErr.Message, "Producto no encontrado")

	mockRepo.AssertNotCalled(t, "Update")
	mockRepo.AssertExpectations(t)
}

func TestProductService_DeleteProduct_Success(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	existingProduct := &entities.Product{
		ID:     1,
		Nombre: "Laptop Gaming",
		Precio: 1500.00,
		Stock:  10,
	}

	mockRepo.On("GetByID", mock.Anything, uint(1)).Return(existingProduct, nil)
	mockRepo.On("Delete", mock.Anything, uint(1)).Return(nil)

	// Act
	err := service.DeleteProduct(context.Background(), 1)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestProductService_DeleteProduct_NotFound(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	mockRepo.On("GetByID", mock.Anything, uint(999)).Return(nil, gorm.ErrRecordNotFound)

	// Act
	err := service.DeleteProduct(context.Background(), 999)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeNotFound, appErr.Type)
	assert.Contains(t, appErr.Message, "Producto no encontrado")

	mockRepo.AssertNotCalled(t, "Delete")
	mockRepo.AssertExpectations(t)
}

func TestProductService_SearchProductsByName_Success(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	searchTerm := "gaming"
	expectedProducts := []*entities.Product{
		{
			ID:     1,
			Nombre: "Laptop Gaming",
			Precio: 1500.00,
			Stock:  10,
		},
		{
			ID:     2,
			Nombre: "Mouse Gaming",
			Precio: 50.00,
			Stock:  25,
		},
	}

	mockRepo.On("GetByName", mock.Anything, searchTerm).Return(expectedProducts, nil)

	// Act
	products, err := service.SearchProductsByName(context.Background(), searchTerm)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedProducts, products)
	assert.Len(t, products, 2)
	mockRepo.AssertExpectations(t)
}

func TestProductService_SearchProductsByName_InvalidQuery(t *testing.T) {
	// Arrange
	mockRepo := new(mocks.MockProductRepository)
	service := NewProductService(mockRepo)

	// Act
	products, err := service.SearchProductsByName(context.Background(), "a") // Muy corto

	// Assert
	assert.Error(t, err)
	assert.Nil(t, products)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeValidation, appErr.Type)
	assert.Contains(t, appErr.Message, "debe tener al menos 2 caracteres")

	mockRepo.AssertNotCalled(t, "GetByName")
}
