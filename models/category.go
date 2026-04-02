package models

import (
	"time"

	"gorm.io/gorm"
)

// Category merepresentasikan tabel categories di database
type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(255);not null" json:"name"`
	Status    string         `gorm:"type:enum('active', 'inactive');default:'active'" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // Soft delete dari GORM
}
