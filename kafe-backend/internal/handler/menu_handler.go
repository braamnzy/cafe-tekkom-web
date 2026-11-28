package handler

import (
    "kafe-backend/internal/dto"
    "kafe-backend/internal/service"
    "kafe-backend/internal/utils"
    "strconv"

    "github.com/gofiber/fiber/v3"
)

type MenuHandler struct {
    service service.MenuService
}

func NewMenuHandler(s service.MenuService) *MenuHandler {
    return &MenuHandler{service: s}
}

func (h *MenuHandler) DaftarMenu(c fiber.Ctx) error {
    page, _ := strconv.Atoi(c.Query("page", "1"))
    limit, _ := strconv.Atoi(c.Query("limit", "10"))
    search := c.Query("search", "")
    kategori := c.Query("kategori", "")

    items, validPage, validLimit, total, err := h.service.Daftar(page, limit, search, kategori)
    if err != nil {
        return err
    }

    return utils.SuksesPaginasi(c, items, validPage, validLimit, total, "berhasil mengambil daftar menu")
}

func (h *MenuHandler) DetailMenu(c fiber.Ctx) error {
    id, err := strconv.ParseUint(c.Params("id"), 10, 64)
    if err != nil {
        return utils.Gagal(c, fiber.StatusBadRequest, "id menu tidak valid")
    }

    res, err := h.service.Detail(uint(id))
    if err != nil {
        return err
    }

    return utils.Sukses(c, res, "berhasil mengambil detail menu")
}

func (h *MenuHandler) BuatMenu(c fiber.Ctx) error {
    var req dto.MenuRequest
    if err := c.Bind().Body(&req); err != nil {
        return utils.Gagal(c, fiber.StatusBadRequest, "format JSON tidak valid")
    }

    if errs := utils.Validasi(req); len(errs) > 0 {
        return utils.GagalValidasi(c, errs)
    }

    res, err := h.service.Buat(req)
    if err != nil {
        return err
    }

    return utils.SuksesCreate(c, res, "menu berhasil ditambahkan")
}

func (h *MenuHandler) UpdateMenu(c fiber.Ctx) error {
    id, err := strconv.ParseUint(c.Params("id"), 10, 64)
    if err != nil {
        return utils.Gagal(c, fiber.StatusBadRequest, "id menu tidak valid")
    }

    var req dto.MenuRequest
    if err := c.Bind().Body(&req); err != nil {
        return utils.Gagal(c, fiber.StatusBadRequest, "format JSON tidak valid")
    }

    if errs := utils.Validasi(req); len(errs) > 0 {
        return utils.GagalValidasi(c, errs)
    }

    res, err := h.service.Update(uint(id), req)
    if err != nil {
        return err
    }

    return utils.Sukses(c, res, "menu berhasil diperbarui")
}

func (h *MenuHandler) HapusMenu(c fiber.Ctx) error {
    id, err := strconv.ParseUint(c.Params("id"), 10, 64)
    if err != nil {
        return utils.Gagal(c, fiber.StatusBadRequest, "id menu tidak valid")
    }

    if err := h.service.Hapus(uint(id)); err != nil {
        return err
    }

    return utils.Sukses(c, nil, "menu berhasil dihapus")
}
