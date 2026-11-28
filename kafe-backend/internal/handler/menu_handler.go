// SLOT A — isi di prompt anggota
package handler

import (
    "kafe-backend/internal/service"
    "kafe-backend/internal/utils"

    "github.com/gofiber/fiber/v3"
)

type MenuHandler struct {
    menuService service.MenuService
}

func NewMenuHandler(menuService service.MenuService) *MenuHandler {
    return &MenuHandler{menuService: menuService}
}

func (h *MenuHandler) DaftarMenu(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *MenuHandler) DetailMenu(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *MenuHandler) BuatMenu(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *MenuHandler) UpdateMenu(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *MenuHandler) HapusMenu(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}
