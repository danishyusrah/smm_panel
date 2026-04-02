package models

import (
	"time"

	"gorm.io/gorm"
)

// BalanceLog merepresentasikan tabel balance_logs di database untuk mencatat mutasi saldo
type BalanceLog struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	User      User           `gorm:"foreignKey:UserID" json:"user"`                     // Relasi ke tabel users
	Type      string         `gorm:"type:enum('credit', 'debit');not null" json:"type"` // 'credit' untuk saldo masuk, 'debit' untuk saldo keluar
	Amount    float64        `gorm:"type:decimal(15,2);not null" json:"amount"`         // Jumlah saldo yang dimutasi
	Note      string         `gorm:"type:varchar(255);not null" json:"note"`            // Keterangan, misal: "Order #123", "Refund Order #124", "Deposit #1"
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
