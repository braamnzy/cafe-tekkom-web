package model

import "time"

type Menu struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `json:"nama"`
	Harga     float64   `json:"harga"`
	Kategori  string    `json:"kategori"` // kopi | non-kopi | makanan | snack
	CreatedAt time.Time `json:"created_at"`
}