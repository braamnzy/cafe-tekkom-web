package utils

import "github.com/gofiber/fiber/v3"

type Meta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

type Response struct {
	Sukses bool              `json:"sukses"`
	Data   interface{}       `json:"data"`
	Meta   *Meta             `json:"meta,omitempty"`
	Pesan  string            `json:"pesan"`
	Errors map[string]string `json:"errors,omitempty"`
}

func Sukses(c fiber.Ctx, data interface{}, pesan string) error {
	return c.Status(fiber.StatusOK).JSON(Response{
		Sukses: true,
		Data:   data,
		Pesan:  pesan,
	})
}

func SuksesCreate(c fiber.Ctx, data interface{}, pesan string) error {
	return c.Status(fiber.StatusCreated).JSON(Response{
		Sukses: true,
		Data:   data,
		Pesan:  pesan,
	})
}

func SuksesPaginasi(c fiber.Ctx, data interface{}, page, limit int, total int64, pesan string) error {
	return c.Status(fiber.StatusOK).JSON(Response{
		Sukses: true,
		Data:   data,
		Meta: &Meta{
			Page:  page,
			Limit: limit,
			Total: total,
		},
		Pesan: pesan,
	})
}

func Gagal(c fiber.Ctx, status int, pesan string) error {
	return c.Status(status).JSON(Response{
		Sukses: false,
		Data:   nil,
		Pesan:  pesan,
	})
}

func GagalValidasi(c fiber.Ctx, errors map[string]string) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(Response{
		Sukses: false,
		Data:   nil,
		Pesan:  "validasi gagal",
		Errors: errors,
	})
}