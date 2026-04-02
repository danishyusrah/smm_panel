package models

import (
	"time"

	"gorm.io/gorm"
)

// User merepresentasikan tabel users di database
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"type:varchar(100);not null" json:"name"`
	Email     string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Password  string         `gorm:"type:varchar(255);not null" json:"-"` // json:"-" agar password tidak ikut terkirim di response API
	Balance   float64        `gorm:"type:decimal(15,2);default:0.00" json:"balance"`
	APIKey    string         `gorm:"type:varchar(100);uniqueIndex" json:"api_key"` // Untuk fitur API jika user menjadi sub-provider
	Role      string         `gorm:"type:enum('admin', 'member');default:'member'" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
