package models

import (
	"time"

	"gorm.io/gorm"
)

// Service merepresentasikan tabel services di database
type Service struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	CategoryID        uint           `gorm:"not null" json:"category_id"`
	Category          Category       `gorm:"foreignKey:CategoryID" json:"category"` // Relasi ke tabel categories
	Name              string         `gorm:"type:varchar(255);not null" json:"name"`
	Min               int            `gorm:"not null" json:"min"`
	Max               int            `gorm:"not null" json:"max"`
	Price             float64        `gorm:"type:decimal(15,2);not null" json:"price"`          // Harga jual ke pengguna panel Anda
	ProviderPrice     float64        `gorm:"type:decimal(15,2);not null" json:"provider_price"` // Harga modal asli dari Medanpedia
	ProviderID        string         `gorm:"type:varchar(50);default:'medanpedia'" json:"provider_id"`
	ProviderServiceID string         `gorm:"type:varchar(50);not null" json:"provider_service_id"` // ID layanan di API Medanpedia
	Status            string         `gorm:"type:enum('active', 'inactive');default:'active'" json:"status"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}
