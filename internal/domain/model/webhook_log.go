package model

import (
	"github.com/google/uuid"
)

type WebhookLog struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Provider string    `gorm:"type:varchar(50);index"`
	EventID  string    `gorm:"type:varchar(255);index"`
	EventType string   `gorm:"type:varchar(100)"`

	Payload []byte `gorm:"type:jsonb"`

	Signature      string `gorm:"type:text"`
	SignatureValid bool   `gorm:"default:false"`

	Status       string `gorm:"type:varchar(20);index;default:'RECEIVED'"` // RECEIVED, PROCESSED, IGNORED, FAILED
	ErrorMessage string `gorm:"type:text"`

	ProcessedAt *int64
	CreatedAt   int64 `gorm:"index"`

	// UNIQUE(provider, event_id) should be added in migration
}