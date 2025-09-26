package entities

import (
	"time"

	"gorm.io/gorm"
)

// Product representa un producto en el dominio
type Product struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Nombre      string         `json:"nombre" gorm:"not null"`
	Descripcion string         `json:"descripcion"`
	Precio      float64        `json:"precio" gorm:"not null"`
	Stock       int            `json:"stock" gorm:"not null;default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// TableName especifica el nombre de la tabla para GORM
func (Product) TableName() string {
	return "products"
}
