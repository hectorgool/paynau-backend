package repositories

import (
	"context"
	"paynau-backend/internal/domain/entities"
	"time"
)

// OrderRepository define las operaciones para el registro de órdenes
type OrderRepository interface {
	Create(ctx context.Context, order *entities.Order) error
	GetByID(ctx context.Context, id uint) (*entities.Order, error)
	GetAll(ctx context.Context) ([]*entities.Order, error)
	GetByProductID(ctx context.Context, productID uint) ([]*entities.Order, error)
	GetByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*entities.Order, error)
	Update(ctx context.Context, order *entities.Order) error
	Delete(ctx context.Context, id uint) error
}
