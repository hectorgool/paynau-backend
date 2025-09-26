package repositories

import (
	"context"
	"paynau-backend/internal/application/repositories"
	"paynau-backend/internal/domain/entities"
	"time"

	"gorm.io/gorm"
)

// GormOrderRepository implementa OrderRepository usando GORM
type GormOrderRepository struct {
	db *gorm.DB
}

// NewGormOrderRepository crea una nueva instancia del repositorio
func NewGormOrderRepository(db *gorm.DB) repositories.OrderRepository {
	return &GormOrderRepository{
		db: db,
	}
}

// Create crea una nueva orden
func (r *GormOrderRepository) Create(ctx context.Context, order *entities.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

// GetByID obtiene una orden por su ID con la información del producto
func (r *GormOrderRepository) GetByID(ctx context.Context, id uint) (*entities.Order, error) {
	var order entities.Order
	err := r.db.WithContext(ctx).Preload("Product").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GetAll obtiene todas las órdenes con la información del producto
func (r *GormOrderRepository) GetAll(ctx context.Context) ([]*entities.Order, error) {
	var orders []*entities.Order
	err := r.db.WithContext(ctx).Preload("Product").Find(&orders).Error
	return orders, err
}

// GetByProductID obtiene todas las órdenes de un producto específico
func (r *GormOrderRepository) GetByProductID(ctx context.Context, productID uint) ([]*entities.Order, error) {
	var orders []*entities.Order
	err := r.db.WithContext(ctx).Preload("Product").Where("id_producto = ?", productID).Find(&orders).Error
	return orders, err
}

// GetByDateRange obtiene órdenes en un rango de fechas
func (r *GormOrderRepository) GetByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*entities.Order, error) {
	var orders []*entities.Order
	err := r.db.WithContext(ctx).Preload("Product").Where("fecha BETWEEN ? AND ?", startDate, endDate).Find(&orders).Error
	return orders, err
}

// Update actualiza una orden existente
func (r *GormOrderRepository) Update(ctx context.Context, order *entities.Order) error {
	return r.db.WithContext(ctx).Save(order).Error
}

// Delete elimina una orden (soft delete)
func (r *GormOrderRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.Order{}, id).Error
}
