package model

import (
	"github.com/google/uuid"
)

type ReleaseJob struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID   uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	ScheduledAt int64     `gorm:"not null;index"`
	Status      string    `gorm:"type:varchar(20);not null;default:'SCHEDULED'"` // SCHEDULED, CANCELLED, EXECUTED
	ExecutedAt  *int64
}
