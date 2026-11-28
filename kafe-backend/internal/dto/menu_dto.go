package dto

type MenuRequest struct {
	Nama     string  `json:"nama" validate:"required,min=2"`
	Harga    float64 `json:"harga" validate:"required,gt=0"`
	Kategori string  `json:"kategori" validate:"required,oneof=kopi non-kopi makanan snack"`
}

type MenuResponse struct {
	ID       uint    `json:"id"`
	Nama     string  `json:"nama"`
	Harga    float64 `json:"harga"`
	Kategori string  `json:"kategori"`
}