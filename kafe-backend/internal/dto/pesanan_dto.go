package dto

import "time"

type PesananRequest struct {
	MemberID *uint         `json:"member_id,omitempty"`
	Items    []ItemRequest `json:"items" validate:"required,min=1,dive"`
}

type ItemRequest struct {
	MenuID uint `json:"menu_id" validate:"required"`
	Jumlah int  `json:"jumlah" validate:"required,min=1"`
}

type PesananResponse struct {
	ID           uint             `json:"id"`
	Member       *MemberResponse  `json:"member,omitempty"`
	Subtotal     float64          `json:"subtotal"`
	DiskonPersen int              `json:"diskon_persen"`
	Total        float64          `json:"total"`
	Status       string           `json:"status"`
	Detail       []DetailResponse `json:"detail"`
	CreatedAt    time.Time        `json:"created_at"`
}

type DetailResponse struct {
	Menu         MenuResponse `json:"menu"`
	Jumlah       int          `json:"jumlah"`
	HargaSatuan  float64      `json:"harga_satuan"`
	SubtotalItem float64      `json:"subtotal_item"`
}