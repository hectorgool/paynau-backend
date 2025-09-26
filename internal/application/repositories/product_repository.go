package repositories

import (
	"context"
	"paynau-backend/internal/domain/entities"
)

// ProductRepository define las operaciones CRUD para productos
type ProductRepository interface {
	Create(ctx context.Context, product *entities.Product) error
	GetByID(ctx context.Context, id uint) (*entities.Product, error)
	GetAll(ctx context.Context) ([]*entities.Product, error)
	Update(ctx context.Context, product *entities.Product) error
	Delete(ctx context.Context, id uint) error
	GetByName(ctx context.Context, name string) ([]*entities.Product, error)
	UpdateStock(ctx context.Context, id uint, stock int) error
}
