package mocks

import (
	"context"

	"paynau-backend/internal/domain/entities"

	"github.com/stretchr/testify/mock"
)

// MockProductRepository es un mock del ProductRepository para testing
type MockProductRepository struct {
	mock.Mock
}

// Create mock implementation
func (m *MockProductRepository) Create(ctx context.Context, product *entities.Product) error {
	args := m.Called(ctx, product)
	return args.Error(0)
}

// GetByID mock implementation
func (m *MockProductRepository) GetByID(ctx context.Context, id uint) (*entities.Product, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Product), args.Error(1)
}

// GetAll mock implementation
func (m *MockProductRepository) GetAll(ctx context.Context) ([]*entities.Product, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Product), args.Error(1)
}

// Update mock implementation
func (m *MockProductRepository) Update(ctx context.Context, product *entities.Product) error {
	args := m.Called(ctx, product)
	return args.Error(0)
}

// Delete mock implementation
func (m *MockProductRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// GetByName mock implementation
func (m *MockProductRepository) GetByName(ctx context.Context, name string) ([]*entities.Product, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Product), args.Error(1)
}

// UpdateStock mock implementation
func (m *MockProductRepository) UpdateStock(ctx context.Context, id uint, newStock int) error {
	args := m.Called(ctx, id, newStock)
	return args.Error(0)
}
