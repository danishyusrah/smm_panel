package models

import (
	"time"

	"gorm.io/gorm"
)

// Deposit merepresentasikan tabel deposits di database
type Deposit struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	UserID            uint           `gorm:"not null;index" json:"user_id"`
	User              User           `gorm:"foreignKey:UserID" json:"user"`                       // Relasi ke tabel users
	Method            string         `gorm:"type:varchar(100);not null" json:"method"`            // Contoh: 'Tripay - QRIS', 'Transfer BCA'
	Amount            float64        `gorm:"type:decimal(15,2);not null" json:"amount"`           // Jumlah tagihan yang harus dibayar user
	BalanceReceived   float64        `gorm:"type:decimal(15,2);not null" json:"balance_received"` // Saldo bersih yang akan didapatkan user
	Status            string         `gorm:"type:enum('pending', 'success', 'canceled');default:'pending'" json:"status"`
	ProviderReference string         `gorm:"type:varchar(100)" json:"provider_reference"` // Referensi ID dari payment gateway (misal: Tripay reference)
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}
