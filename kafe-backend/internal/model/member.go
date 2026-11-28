package model

import "time"

type Member struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `json:"nama"`
	Telepon   string    `gorm:"unique" json:"telepon"`
	Diskon    int       `json:"diskon"` // persen 0-100
	Aktif     bool      `json:"aktif"`
	CreatedAt time.Time `json:"created_at"`
}