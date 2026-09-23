package model

import (
	"github.com/google/uuid"
)

type PaymentMethod struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	GatewayID string    `gorm:"type:varchar(50);not null"`
	CardToken string    `gorm:"type:varchar(255);not null"`
	CardBrand string    `gorm:"type:varchar(20)"`
	Last4     string    `gorm:"type:char(4);not null"`
	IsDefault bool      `gorm:"not null;default:false"`
	CreatedAt int64     `gorm:"not null"`
	RevokedAt *int64    `gorm:"index"` // soft delete when revoked

	// Unique constraint enforced via db index in migration or gorm tag if supported, but typically better explicitly:
	// UNIQUE(user_id, gateway_id, card_token)
}
