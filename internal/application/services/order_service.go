package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"paynau-backend/internal/application/repositories"
	"paynau-backend/internal/domain/entities"

	"gorm.io/gorm"
)

// OrderService define los casos de uso para órdenes
type OrderService interface {
	CreateOrder(ctx context.Context, order *entities.Order) error
	GetOrderByID(ctx context.Context, id uint) (*entities.Order, error)
	GetAllOrders(ctx context.Context) ([]*entities.Order, error)
	UpdateOrder(ctx context.Context, order *entities.Order) error
	DeleteOrder(ctx context.Context, id uint) error
	GetOrdersByProductID(ctx context.Context, productID uint) ([]*entities.Order, error)
	GetOrdersByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*entities.Order, error)
}

// orderService implementa OrderService
type orderService struct {
	orderRepo   repositories.OrderRepository
	productRepo repositories.ProductRepository
	db          *gorm.DB
}

// NewOrderService crea una nueva instancia del servicio
func NewOrderService(orderRepo repositories.OrderRepository, productRepo repositories.ProductRepository, db *gorm.DB) OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		db:          db,
	}
}

// CreateOrder crea una nueva orden con manejo seguro de stock usando transacciones
func (s *orderService) CreateOrder(ctx context.Context, order *entities.Order) error {
	// Validaciones de negocio
	if order.IDProducto == 0 {
		return errors.New("ID del producto es requerido")
	}
	if order.Cantidad <= 0 {
		return errors.New("cantidad debe ser mayor a 0")
	}

	// Si no hay DB (testing), usar repositorios directamente
	if s.db == nil {
		// Verificar que el producto existe
		product, err := s.productRepo.GetByID(ctx, order.IDProducto)
		if err != nil {
			return errors.New("Producto no encontrado")
		}

		// Verificar stock disponible
		if product.Stock < order.Cantidad {
			return fmt.Errorf("stock insuficiente. Disponible: %d, Solicitado: %d", product.Stock, order.Cantidad)
		}

		// Calcular total y establecer fecha
		order.Total = product.Precio * float64(order.Cantidad)
		order.Fecha = time.Now()

		// Crear la orden
		if err := s.orderRepo.Create(ctx, order); err != nil {
			return err
		}

		// Actualizar stock del producto
		newStock := product.Stock - order.Cantidad
		return s.productRepo.UpdateStock(ctx, order.IDProducto, newStock)
	}

	// Usar transacción para garantizar consistencia
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Obtener el producto con bloqueo para evitar condiciones de carrera
		var product entities.Product
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&product, order.IDProducto).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("producto no encontrado")
			}
			return fmt.Errorf("error al obtener producto: %w", err)
		}

		// Verificar stock disponible
		if product.Stock < order.Cantidad {
			return fmt.Errorf("stock insuficiente. Disponible: %d, Solicitado: %d", product.Stock, order.Cantidad)
		}

		// Calcular total
		order.Total = product.Precio * float64(order.Cantidad)
		order.Fecha = time.Now()

		// Crear la orden
		if err := tx.Create(order).Error; err != nil {
			return fmt.Errorf("error al crear orden: %w", err)
		}

		// Actualizar stock del producto
		newStock := product.Stock - order.Cantidad
		if err := tx.Model(&product).Update("stock", newStock).Error; err != nil {
			return fmt.Errorf("error al actualizar stock: %w", err)
		}

		return nil
	})
}

// GetOrderByID obtiene una orden por su ID
func (s *orderService) GetOrderByID(ctx context.Context, id uint) (*entities.Order, error) {
	if id == 0 {
		return nil, errors.New("ID de orden inválido")
	}
	return s.orderRepo.GetByID(ctx, id)
}

// GetAllOrders obtiene todas las órdenes
func (s *orderService) GetAllOrders(ctx context.Context) ([]*entities.Order, error) {
	return s.orderRepo.GetAll(ctx)
}

// UpdateOrder actualiza una orden existente
func (s *orderService) UpdateOrder(ctx context.Context, order *entities.Order) error {
	// Validaciones de negocio
	if order.ID == 0 {
		return errors.New("ID de orden inválido")
	}
	if order.IDProducto == 0 {
		return errors.New("ID de producto es requerido")
	}
	if order.Cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor a 0")
	}

	// Verificar que la orden existe
	existingOrder, err := s.orderRepo.GetByID(ctx, order.ID)
	if err != nil {
		return errors.New("orden no encontrada")
	}

	// Si se cambió el producto o la cantidad, manejar el stock
	if existingOrder.IDProducto != order.IDProducto || existingOrder.Cantidad != order.Cantidad {
		return s.db.Transaction(func(tx *gorm.DB) error {
			// Restaurar stock del producto anterior si cambió el producto
			if existingOrder.IDProducto != order.IDProducto {
				var oldProduct entities.Product
				if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&oldProduct, existingOrder.IDProducto).Error; err != nil {
					return fmt.Errorf("error al obtener producto anterior: %w", err)
				}
				if err := tx.Model(&oldProduct).Update("stock", oldProduct.Stock+existingOrder.Cantidad).Error; err != nil {
					return fmt.Errorf("error al restaurar stock del producto anterior: %w", err)
				}
			}

			// Obtener el nuevo producto
			var newProduct entities.Product
			if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&newProduct, order.IDProducto).Error; err != nil {
				return fmt.Errorf("error al obtener nuevo producto: %w", err)
			}

			// Calcular la diferencia de stock necesaria
			stockDiff := order.Cantidad
			if existingOrder.IDProducto == order.IDProducto {
				stockDiff = order.Cantidad - existingOrder.Cantidad
			}

			// Verificar stock disponible
			if newProduct.Stock < stockDiff {
				return fmt.Errorf("stock insuficiente. Disponible: %d, Necesario: %d", newProduct.Stock, stockDiff)
			}

			// Actualizar stock del nuevo producto
			if err := tx.Model(&newProduct).Update("stock", newProduct.Stock-stockDiff).Error; err != nil {
				return fmt.Errorf("error al actualizar stock: %w", err)
			}

			// Recalcular total
			order.Total = newProduct.Precio * float64(order.Cantidad)

			// Actualizar la orden
			if err := tx.Save(order).Error; err != nil {
				return fmt.Errorf("error al actualizar orden: %w", err)
			}

			return nil
		})
	}

	// Si solo cambió información que no afecta el stock, actualizar directamente
	return s.orderRepo.Update(ctx, order)
}

// DeleteOrder elimina una orden y restaura el stock
func (s *orderService) DeleteOrder(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("ID de orden inválido")
	}

	// Obtener la orden para restaurar el stock
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return errors.New("orden no encontrada")
	}

	// Usar transacción para restaurar stock y eliminar orden
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Obtener el producto con bloqueo
		var product entities.Product
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&product, order.IDProducto).Error; err != nil {
			return fmt.Errorf("error al obtener producto: %w", err)
		}

		// Restaurar stock
		if err := tx.Model(&product).Update("stock", product.Stock+order.Cantidad).Error; err != nil {
			return fmt.Errorf("error al restaurar stock: %w", err)
		}

		// Eliminar la orden
		if err := tx.Delete(&entities.Order{}, id).Error; err != nil {
			return fmt.Errorf("error al eliminar orden: %w", err)
		}

		return nil
	})
}

// GetOrdersByProductID obtiene órdenes por ID de producto
func (s *orderService) GetOrdersByProductID(ctx context.Context, productID uint) ([]*entities.Order, error) {
	if productID == 0 {
		return nil, errors.New("ID de producto inválido")
	}
	return s.orderRepo.GetByProductID(ctx, productID)
}

// GetOrdersByDateRange obtiene órdenes por rango de fechas
func (s *orderService) GetOrdersByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*entities.Order, error) {
	if startDate.After(endDate) {
		return nil, errors.New("la fecha de inicio no puede ser posterior a la fecha de fin")
	}
	return s.orderRepo.GetByDateRange(ctx, startDate, endDate)
}
