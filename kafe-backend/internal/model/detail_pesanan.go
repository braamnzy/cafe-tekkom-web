package model

type DetailPesanan struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	PesananID    uint    `json:"pesanan_id"`
	MenuID       uint    `json:"menu_id"`
	Jumlah       int     `json:"jumlah"`
	HargaSatuan  float64 `json:"harga_satuan"`
	SubtotalItem float64 `json:"subtotal_item"`
	Menu         *Menu   `gorm:"foreignKey:MenuID" json:"menu,omitempty"`
}