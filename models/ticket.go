package models

import (
	"time"

	"gorm.io/gorm"
)

// Ticket merepresentasikan tabel tiket bantuan
type Ticket struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	User      User           `gorm:"foreignKey:UserID" json:"user"`
	Subject   string         `gorm:"type:varchar(255);not null" json:"subject"`
	Status    string         `gorm:"type:enum('open', 'answered', 'closed');default:'open'" json:"status"`
	Messages  []TicketMessage `gorm:"foreignKey:TicketID" json:"messages"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TicketMessage merepresentasikan pesan di dalam sebuah tiket
type TicketMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TicketID  uint      `gorm:"not null;index" json:"ticket_id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"user"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	CreatedAt time.Time `json:"created_at"`
}
