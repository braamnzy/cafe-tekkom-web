// SLOT A — isi di prompt anggota
package handler

import (
    "kafe-backend/internal/service"
    "kafe-backend/internal/utils"

    "github.com/gofiber/fiber/v3"
)

type AuthHandler struct {
    authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
    return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *AuthHandler) Profil(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
    return utils.Gagal(c, 501, "belum diimplementasi")
}
