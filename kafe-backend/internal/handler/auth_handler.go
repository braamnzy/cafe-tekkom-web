package handler

import (
    "kafe-backend/internal/dto"
    "kafe-backend/internal/service"
    "kafe-backend/internal/utils"

    "github.com/gofiber/fiber/v3"
)

type AuthHandler struct {
    service service.AuthService
}

func NewAuthHandler(s service.AuthService) *AuthHandler {
    return &AuthHandler{service: s}
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
    var req dto.RegisterRequest
    if err := c.Bind().Body(&req); err != nil {
        return utils.Gagal(c, fiber.StatusBadRequest, "format JSON tidak valid")
    }

    if errs := utils.Validasi(req); len(errs) > 0 {
        return utils.GagalValidasi(c, errs)
    }

    user, token, err := h.service.Register(req)
    if err != nil {
        return err
    }

    res := dto.AuthResponse{
        Token: token,
        User: dto.UserResponse{
            ID:    user.ID,
            Nama:  user.Nama,
            Email: user.Email,
            Role:  user.Role,
        },
    }

    return utils.SuksesCreate(c, res, "registrasi berhasil")
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
    var req dto.LoginRequest
    if err := c.Bind().Body(&req); err != nil {
        return utils.Gagal(c, fiber.StatusBadRequest, "format JSON tidak valid")
    }

    if errs := utils.Validasi(req); len(errs) > 0 {
        return utils.GagalValidasi(c, errs)
    }

    user, token, err := h.service.Login(req)
    if err != nil {
        return err
    }

    res := dto.AuthResponse{
        Token: token,
        User: dto.UserResponse{
            ID:    user.ID,
            Nama:  user.Nama,
            Email: user.Email,
            Role:  user.Role,
        },
    }

    return utils.Sukses(c, res, "login berhasil")
}

func (h *AuthHandler) Profil(c fiber.Ctx) error {
    userID, ok := c.Locals("user_id").(uint)
    if !ok {
        return utils.Gagal(c, fiber.StatusUnauthorized, "user tidak terautentikasi")
    }

    user, err := h.service.Profil(userID)
    if err != nil {
        return err
    }

    res := dto.UserResponse{
        ID:    user.ID,
        Nama:  user.Nama,
        Email: user.Email,
        Role:  user.Role,
    }

    return utils.Sukses(c, res, "berhasil mengambil profil")
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
    return utils.Sukses(c, nil, "logout berhasil")
}
