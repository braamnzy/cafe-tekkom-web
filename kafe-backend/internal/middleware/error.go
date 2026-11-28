package middleware

import (
	"errors"
	"kafe-backend/internal/utils"
	"log"

	"github.com/gofiber/fiber/v3"
)

func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	pesan := "terjadi kesalahan pada server"

	var e *fiber.Error
	if errors.As(err, &e) {
		code = e.Code
		if code != fiber.StatusInternalServerError {
			pesan = e.Message
		}
	}

	if code == fiber.StatusInternalServerError {
		log.Printf("[ERROR] %v", err)
	}

	return utils.Gagal(c, code, pesan)
}