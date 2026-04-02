package models

import (
	"time"

	"gorm.io/gorm"
)

// Order merepresentasikan tabel orders di database
type Order struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	UserID          uint           `gorm:"not null;index" json:"user_id"`
	User            User           `gorm:"foreignKey:UserID" json:"user"` // Relasi ke tabel users
	ServiceID       uint           `gorm:"not null;index" json:"service_id"`
	Service         Service        `gorm:"foreignKey:ServiceID" json:"service"` // Relasi ke tabel services
	Target          string         `gorm:"type:text;not null" json:"target"`    // URL atau Username target
	Quantity        int            `gorm:"not null" json:"quantity"`
	Price           float64        `gorm:"type:decimal(15,2);not null" json:"price"` // Total harga pesanan yang dipotong dari saldo user
	StartCount      int            `gorm:"default:0" json:"start_count"`             // Jumlah awal (misal: followers sebelum di-order)
	Remains         int            `gorm:"default:0" json:"remains"`                 // Sisa yang belum terkirim (jika status partial)
	Status          string         `gorm:"type:enum('pending', 'processing', 'success', 'error', 'partial');default:'pending'" json:"status"`
	ProviderOrderID string         `gorm:"type:varchar(50)" json:"provider_order_id"` // ID Pesanan dari provider (Medanpedia) untuk cek status
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}
