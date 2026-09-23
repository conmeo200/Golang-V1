package model

import (
	"github.com/google/uuid"
)

type InventoryReservation struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID  uuid.UUID `gorm:"type:uuid;not null;index"`
	ProductVariantID uuid.UUID `gorm:"type:uuid;not null;index"`
	Quantity   int       `gorm:"not null"`
	Status     string    `gorm:"type:varchar(20);not null;default:'ACTIVE'"` // ACTIVE, RELEASED, COMMITTED
	ReservedAt int64     `gorm:"not null"`
	ReleasedAt *int64
}
