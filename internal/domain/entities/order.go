package entities

import (
	"time"

	"gorm.io/gorm"
)

// Order representa una orden en el dominio
type Order struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	IDProducto uint           `json:"id_producto" gorm:"not null"`
	Cantidad   int            `json:"cantidad" gorm:"not null"`
	Total      float64        `json:"total" gorm:"not null"`
	Fecha      time.Time      `json:"fecha" gorm:"not null"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relación con Product
	Product Product `json:"product" gorm:"foreignKey:IDProducto"`
}

// TableName especifica el nombre de la tabla para GORM
func (Order) TableName() string {
	return "orders"
}
