package models

import "time"

type Ticket struct {
	ID        uint          `gorm:"primaryKey" json:"id"`
	UserID    uint          `json:"user_id"`
	User      User          `gorm:"foreignKey:UserID" json:"user"` // Relasi ke User yang membuat tiket
	Subject   string        `json:"subject"`
	Status    string        `json:"status"` // "open", "answered", "closed"
	Replies   []TicketReply `gorm:"foreignKey:TicketID" json:"replies"` // Relasi 1 tiket memiliki banyak balasan
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// TicketReply merepresentasikan setiap balasan pesan di dalam sebuah tiket
type TicketReply struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TicketID  uint      `json:"ticket_id"`
	UserID    uint      `json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"user"` // Relasi ke User (Bisa Admin atau Member yang membalas)
	Message   string    `gorm:"type:text" json:"message"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
