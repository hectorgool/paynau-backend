package repositories

import (
	"context"
	"paynau-backend/internal/application/repositories"
	"paynau-backend/internal/domain/entities"

	"gorm.io/gorm"
)

// GormProductRepository implementa ProductRepository usando GORM
type GormProductRepository struct {
	db *gorm.DB
}

// NewGormProductRepository crea una nueva instancia del repositorio
func NewGormProductRepository(db *gorm.DB) repositories.ProductRepository {
	return &GormProductRepository{
		db: db,
	}
}

// Create crea un nuevo producto
func (r *GormProductRepository) Create(ctx context.Context, product *entities.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

// GetByID obtiene un producto por su ID
func (r *GormProductRepository) GetByID(ctx context.Context, id uint) (*entities.Product, error) {
	var product entities.Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// GetAll obtiene todos los productos
func (r *GormProductRepository) GetAll(ctx context.Context) ([]*entities.Product, error) {
	var products []*entities.Product
	err := r.db.WithContext(ctx).Find(&products).Error
	return products, err
}

// Update actualiza un producto existente
func (r *GormProductRepository) Update(ctx context.Context, product *entities.Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}

// Delete elimina un producto (soft delete)
func (r *GormProductRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.Product{}, id).Error
}

// GetByName busca productos por nombre (búsqueda parcial)
func (r *GormProductRepository) GetByName(ctx context.Context, name string) ([]*entities.Product, error) {
	var products []*entities.Product
	err := r.db.WithContext(ctx).Where("nombre LIKE ?", "%"+name+"%").Find(&products).Error
	return products, err
}

// UpdateStock actualiza el stock de un producto
func (r *GormProductRepository) UpdateStock(ctx context.Context, id uint, stock int) error {
	return r.db.WithContext(ctx).Model(&entities.Product{}).Where("id = ?", id).Update("stock", stock).Error
}
