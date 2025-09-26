package mocks

import (
	"context"
	"time"

	"paynau-backend/internal/domain/entities"

	"github.com/stretchr/testify/mock"
)

// MockOrderRepository es un mock del OrderRepository para testing
type MockOrderRepository struct {
	mock.Mock
}

// Create mock implementation
func (m *MockOrderRepository) Create(ctx context.Context, order *entities.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

// GetByID mock implementation
func (m *MockOrderRepository) GetByID(ctx context.Context, id uint) (*entities.Order, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Order), args.Error(1)
}

// GetAll mock implementation
func (m *MockOrderRepository) GetAll(ctx context.Context) ([]*entities.Order, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Order), args.Error(1)
}

// Update mock implementation
func (m *MockOrderRepository) Update(ctx context.Context, order *entities.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

// Delete mock implementation
func (m *MockOrderRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// GetByProductID mock implementation
func (m *MockOrderRepository) GetByProductID(ctx context.Context, productID uint) ([]*entities.Order, error) {
	args := m.Called(ctx, productID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Order), args.Error(1)
}

// GetByDateRange mock implementation
func (m *MockOrderRepository) GetByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*entities.Order, error) {
	args := m.Called(ctx, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Order), args.Error(1)
}
