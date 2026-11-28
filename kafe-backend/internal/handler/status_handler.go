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
	return utils.Sukses(c, map[string]string{"status": "ok"}, "ok")
}