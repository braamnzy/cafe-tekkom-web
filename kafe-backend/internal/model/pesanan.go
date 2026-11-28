package model

import "time"

type Pesanan struct {
	ID           uint            `gorm:"primaryKey" json:"id"`
	UserID       uint            `json:"user_id"`
	MemberID     *uint           `json:"member_id,omitempty"`
	Subtotal     float64         `json:"subtotal"`
	DiskonPersen int             `json:"diskon_persen"`
	Total        float64         `json:"total"`
	Status       string          `json:"status"` // menunggu | diproses | selesai
	CreatedAt    time.Time       `json:"created_at"`
	Member       *Member         `gorm:"foreignKey:MemberID" json:"member,omitempty"`
	Detail       []DetailPesanan `gorm:"foreignKey:PesananID" json:"detail,omitempty"`
}