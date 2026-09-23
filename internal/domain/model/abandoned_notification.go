package model

import (
	"github.com/google/uuid"
)

type AbandonedNotification struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID   uuid.UUID `gorm:"type:uuid;not null;index"`
	Channel     string    `gorm:"type:varchar(20);not null"` // 'email', 'push'
	VoucherCode string    `gorm:"type:varchar(30)"`
	SentAt      int64     `gorm:"not null"`
}
