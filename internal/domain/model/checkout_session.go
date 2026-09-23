package model

import (
	"github.com/google/uuid"
)

type CheckoutSession struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CartID      uuid.UUID `gorm:"type:uuid;not null;index:idx_active_session,unique,where:status IN ('PENDING','RESERVED')"`
	UserID      *uuid.UUID `gorm:"type:uuid;index"`
	Status      string    `gorm:"type:varchar(20);not null;default:'PENDING'"`
	TotalAmount float64   `gorm:"type:numeric(14,2);not null"`
	Version     int       `gorm:"not null;default:0"` // Optimistic lock

	ExpiresAt   *int64 `gorm:"index"`
	ReservedAt  *int64
	PaidAt      *int64
	ExpiredAt   *int64
	CancelledAt *int64

	CreatedAt int64 `gorm:"not null"`
	UpdatedAt int64 `gorm:"not null"`

	// Relationships
	Items []CheckoutSessionItem `gorm:"foreignKey:SessionID"`
}

type CheckoutSessionItem struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID         uuid.UUID `gorm:"type:uuid;not null;index"`
	ProductVariantID  uuid.UUID `gorm:"type:uuid;not null;index"`
	Quantity          int       `gorm:"not null"`
	UnitPriceSnapshot float64   `gorm:"type:numeric(14,2);not null"`
}
