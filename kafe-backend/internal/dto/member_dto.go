package dto

type MemberRequest struct {
	Nama    string `json:"nama" validate:"required,min=2"`
	Telepon string `json:"telepon" validate:"required,min=8,max=15"`
	Diskon  int    `json:"diskon" validate:"min=0,max=100"`
	Aktif   bool   `json:"aktif"`
}

type MemberResponse struct {
	ID      uint   `json:"id"`
	Nama    string `json:"nama"`
	Telepon string `json:"telepon"`
	Diskon  int    `json:"diskon"`
	Aktif   bool   `json:"aktif"`
}