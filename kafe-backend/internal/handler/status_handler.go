// SLOT A — isi di prompt anggota
package handler

import (
    "kafe-backend/internal/utils"

    "github.com/gofiber/fiber/v3"
)

type StatusHandler struct{}

func NewStatusHandler() *StatusHandler {
    return &StatusHandler{}
}

func (h *StatusHandler) Status(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}
