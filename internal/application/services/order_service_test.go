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

func TestOrderService_CreateOrder_Success(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	// Crear el servicio usando NewOrderService para evitar problemas con transacciones
	service := NewOrderService(mockOrderRepo, mockProductRepo, nil)

	order := &entities.Order{
		IDProducto: 1,
		Cantidad:   2,
	}

	product := &entities.Product{
		ID:     1,
		Nombre: "Laptop Gaming",
		Precio: 1500.00,
		Stock:  10,
	}

	// Configurar mocks para simular transacción exitosa
	mockProductRepo.On("GetByID", mock.Anything, uint(1)).Return(product, nil)
	mockOrderRepo.On("Create", mock.Anything, mock.AnythingOfType("*entities.Order")).Return(nil)
	mockProductRepo.On("UpdateStock", mock.Anything, uint(1), 8).Return(nil)

	// Act
	err := service.CreateOrder(context.Background(), order)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, float64(3000.00), order.Total) // 1500 * 2
	assert.NotZero(t, order.Fecha)

	mockProductRepo.AssertExpectations(t)
	mockOrderRepo.AssertExpectations(t)
}

func TestOrderService_CreateOrder_ValidationError_InvalidProductID(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := NewOrderService(mockOrderRepo, mockProductRepo, nil)

	order := &entities.Order{
		IDProducto: 0, // ID inválido
		Cantidad:   2,
	}

	// Act
	err := service.CreateOrder(context.Background(), order)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ID del producto es requerido")

	// No debe llamar a los repositorios si falla la validación
	mockProductRepo.AssertNotCalled(t, "GetByID")
	mockOrderRepo.AssertNotCalled(t, "Create")
}

func TestOrderService_CreateOrder_ValidationError_InvalidQuantity(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := NewOrderService(mockOrderRepo, mockProductRepo, nil)

	order := &entities.Order{
		IDProducto: 1,
		Cantidad:   0, // Cantidad inválida
	}

	// Act
	err := service.CreateOrder(context.Background(), order)

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cantidad debe ser mayor a 0")

	mockProductRepo.AssertNotCalled(t, "GetByID")
	mockOrderRepo.AssertNotCalled(t, "Create")
}

func TestOrderService_CreateOrder_ProductNotFound(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	order := &entities.Order{
		IDProducto: 999, // Producto inexistente
		Cantidad:   2,
	}

	mockProductRepo.On("GetByID", mock.Anything, uint(999)).Return(nil, gorm.ErrRecordNotFound)

	// Act
	err := service.CreateOrder(context.Background(), order)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeNotFound, appErr.Type)
	assert.Contains(t, appErr.Message, "Producto no encontrado")

	mockProductRepo.AssertExpectations(t)
	mockOrderRepo.AssertNotCalled(t, "Create")
}

func TestOrderService_CreateOrder_InsufficientStock(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	order := &entities.Order{
		IDProducto: 1,
		Cantidad:   15, // Más de lo disponible
	}

	product := &entities.Product{
		ID:     1,
		Nombre: "Laptop Gaming",
		Precio: 1500.00,
		Stock:  10, // Solo 10 disponibles
	}

	mockProductRepo.On("GetByID", mock.Anything, uint(1)).Return(product, nil)

	// Act
	err := service.CreateOrder(context.Background(), order)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeConflict, appErr.Type)
	assert.Contains(t, appErr.Message, "stock insuficiente")
	assert.Contains(t, appErr.Message, "Disponible: 10")
	assert.Contains(t, appErr.Message, "Solicitado: 15")

	mockProductRepo.AssertExpectations(t)
	mockOrderRepo.AssertNotCalled(t, "Create")
}

func TestOrderService_GetOrderByID_Success(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	expectedOrder := &entities.Order{
		ID:         1,
		IDProducto: 1,
		Cantidad:   2,
		Total:      3000.00,
		Fecha:      time.Now(),
	}

	mockOrderRepo.On("GetByID", mock.Anything, uint(1)).Return(expectedOrder, nil)

	// Act
	order, err := service.GetOrderByID(context.Background(), 1)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedOrder, order)
	mockOrderRepo.AssertExpectations(t)
}

func TestOrderService_GetOrderByID_InvalidID(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	// Act
	order, err := service.GetOrderByID(context.Background(), 0)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, order)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeValidation, appErr.Type)
	assert.Contains(t, appErr.Message, "ID inválido")

	mockOrderRepo.AssertNotCalled(t, "GetByID")
}

func TestOrderService_GetOrderByID_NotFound(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	mockOrderRepo.On("GetByID", mock.Anything, uint(999)).Return(nil, gorm.ErrRecordNotFound)

	// Act
	order, err := service.GetOrderByID(context.Background(), 999)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, order)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeNotFound, appErr.Type)
	assert.Contains(t, appErr.Message, "Orden no encontrada")

	mockOrderRepo.AssertExpectations(t)
}

func TestOrderService_GetAllOrders_Success(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	expectedOrders := []*entities.Order{
		{
			ID:         1,
			IDProducto: 1,
			Cantidad:   2,
			Total:      3000.00,
		},
		{
			ID:         2,
			IDProducto: 2,
			Cantidad:   1,
			Total:      50.00,
		},
	}

	mockOrderRepo.On("GetAll", mock.Anything).Return(expectedOrders, nil)

	// Act
	orders, err := service.GetAllOrders(context.Background())

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedOrders, orders)
	assert.Len(t, orders, 2)
	mockOrderRepo.AssertExpectations(t)
}

func TestOrderService_DeleteOrder_Success(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	existingOrder := &entities.Order{
		ID:         1,
		IDProducto: 1,
		Cantidad:   2,
		Total:      3000.00,
	}

	product := &entities.Product{
		ID:     1,
		Nombre: "Laptop Gaming",
		Precio: 1500.00,
		Stock:  8, // Stock actual después de la orden
	}

	mockOrderRepo.On("GetByID", mock.Anything, uint(1)).Return(existingOrder, nil)
	mockProductRepo.On("GetByID", mock.Anything, uint(1)).Return(product, nil)
	mockProductRepo.On("UpdateStock", mock.Anything, uint(1), 10).Return(nil) // Restaurar stock
	mockOrderRepo.On("Delete", mock.Anything, uint(1)).Return(nil)

	// Act
	err := service.DeleteOrder(context.Background(), 1)

	// Assert
	assert.NoError(t, err)
	mockOrderRepo.AssertExpectations(t)
	mockProductRepo.AssertExpectations(t)
}

func TestOrderService_DeleteOrder_NotFound(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	mockOrderRepo.On("GetByID", mock.Anything, uint(999)).Return(nil, gorm.ErrRecordNotFound)

	// Act
	err := service.DeleteOrder(context.Background(), 999)

	// Assert
	assert.Error(t, err)
	appErr, ok := errors.IsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, errors.ErrorTypeNotFound, appErr.Type)
	assert.Contains(t, appErr.Message, "Orden no encontrada")

	mockOrderRepo.AssertExpectations(t)
	mockProductRepo.AssertNotCalled(t, "GetByID")
	mockProductRepo.AssertNotCalled(t, "UpdateStock")
	mockOrderRepo.AssertNotCalled(t, "Delete")
}

func TestOrderService_GetOrdersByProductID_Success(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	productID := uint(1)
	expectedOrders := []*entities.Order{
		{
			ID:         1,
			IDProducto: 1,
			Cantidad:   2,
			Total:      3000.00,
		},
		{
			ID:         3,
			IDProducto: 1,
			Cantidad:   1,
			Total:      1500.00,
		},
	}

	mockOrderRepo.On("GetByProductID", mock.Anything, productID).Return(expectedOrders, nil)

	// Act
	orders, err := service.GetOrdersByProductID(context.Background(), productID)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedOrders, orders)
	assert.Len(t, orders, 2)
	mockOrderRepo.AssertExpectations(t)
}

func TestOrderService_GetOrdersByDateRange_Success(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC)

	expectedOrders := []*entities.Order{
		{
			ID:         1,
			IDProducto: 1,
			Cantidad:   2,
			Total:      3000.00,
			Fecha:      time.Date(2024, 6, 15, 10, 0, 0, 0, time.UTC),
		},
	}

	mockOrderRepo.On("GetByDateRange", mock.Anything, startDate, endDate).Return(expectedOrders, nil)

	// Act
	orders, err := service.GetOrdersByDateRange(context.Background(), startDate, endDate)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, expectedOrders, orders)
	assert.Len(t, orders, 1)
	mockOrderRepo.AssertExpectations(t)
}

func TestOrderService_GetOrdersByDateRange_InvalidDateRange(t *testing.T) {
	// Arrange
	mockOrderRepo := new(mocks.MockOrderRepository)
	mockProductRepo := new(mocks.MockProductRepository)

	service := &orderService{
		orderRepo:   mockOrderRepo,
		productRepo: mockProductRepo,
		db:          nil,
	}

	startDate := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC) // Fecha de fin antes que inicio

	// Act
	orders, err := service.GetOrdersByDateRange(context.Background(), startDate, endDate)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, orders)
	assert.Contains(t, err.Error(), "fecha de inicio no puede ser posterior")

	mockOrderRepo.AssertNotCalled(t, "GetByDateRange")
}
