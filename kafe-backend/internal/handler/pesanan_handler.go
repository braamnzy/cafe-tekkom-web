// SLOT C — isi di prompt anggota
package handler

import (
    "kafe-backend/internal/service"
    "kafe-backend/internal/utils"

    "github.com/gofiber/fiber/v3"
)

type PesananHandler struct {
    pesananService service.PesananService
}

func NewPesananHandler(pesananService service.PesananService) *PesananHandler {
    return &PesananHandler{pesananService: pesananService}
}

func (h *PesananHandler) DaftarPesanan(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *PesananHandler) DetailPesanan(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *PesananHandler) BuatPesanan(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *PesananHandler) UpdateStatusPesanan(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *PesananHandler) HapusPesanan(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}
