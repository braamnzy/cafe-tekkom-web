package service

import (
    "errors"
    "kafe-backend/internal/dto"
    "kafe-backend/internal/model"
    "kafe-backend/internal/repository"
    "strings"

    "github.com/gofiber/fiber/v3"
    "gorm.io/gorm"
)

type MenuService interface {
    Daftar(page, limit int, search, kategori string) ([]dto.MenuResponse, int, int, int64, error)
    Detail(id uint) (*dto.MenuResponse, error)
    Buat(req dto.MenuRequest) (*dto.MenuResponse, error)
    Update(id uint, req dto.MenuRequest) (*dto.MenuResponse, error)
    Hapus(id uint) error
}

type menuService struct {
    repo repository.MenuRepo
}

func NewMenuService(repo repository.MenuRepo) MenuService {
    return &menuService{repo: repo}
}

func toMenuResponse(m model.Menu) dto.MenuResponse {
    return dto.MenuResponse{
        ID:       m.ID,
        Nama:     m.Nama,
        Harga:    m.Harga,
        Kategori: m.Kategori,
    }
}

func (s *menuService) Daftar(page, limit int, search, kategori string) ([]dto.MenuResponse, int, int, int64, error) {
    if page < 1 {
        page = 1
    }
    if limit < 1 {
        limit = 10
    }
    if limit > 100 {
        limit = 100
    }

    menus, total, err := s.repo.FindAll(page, limit, strings.TrimSpace(search), strings.TrimSpace(kategori))
    if err != nil {
        return nil, page, limit, 0, fiber.NewError(fiber.StatusInternalServerError, "gagal mengambil daftar menu")
    }

    items := make([]dto.MenuResponse, 0, len(menus))
    for _, m := range menus {
        items = append(items, toMenuResponse(m))
    }

    return items, page, limit, total, nil
}

func (s *menuService) Detail(id uint) (*dto.MenuResponse, error) {
    menu, err := s.repo.FindByID(id)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, fiber.NewError(fiber.StatusNotFound, "menu tidak ditemukan")
        }
        return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal mengambil detail menu")
    }

    res := toMenuResponse(*menu)
    return &res, nil
}

func (s *menuService) Buat(req dto.MenuRequest) (*dto.MenuResponse, error) {
    menu := model.Menu{
        Nama:     strings.TrimSpace(req.Nama),
        Harga:    req.Harga,
        Kategori: strings.TrimSpace(req.Kategori),
    }

    if err := s.repo.Create(&menu); err != nil {
        return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal menambahkan menu")
    }

    res := toMenuResponse(menu)
    return &res, nil
}

func (s *menuService) Update(id uint, req dto.MenuRequest) (*dto.MenuResponse, error) {
    menu, err := s.repo.FindByID(id)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, fiber.NewError(fiber.StatusNotFound, "menu tidak ditemukan")
        }
        return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal mengambil data menu")
    }

    menu.Nama = strings.TrimSpace(req.Nama)
    menu.Harga = req.Harga
    menu.Kategori = strings.TrimSpace(req.Kategori)

    if err := s.repo.Update(menu); err != nil {
        return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal memperbarui menu")
    }

    res := toMenuResponse(*menu)
    return &res, nil
}

func (s *menuService) Hapus(id uint) error {
    _, err := s.repo.FindByID(id)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return fiber.NewError(fiber.StatusNotFound, "menu tidak ditemukan")
        }
        return fiber.NewError(fiber.StatusInternalServerError, "gagal mengambil data menu")
    }

    if err := s.repo.Delete(id); err != nil {
        return fiber.NewError(fiber.StatusInternalServerError, "gagal menghapus menu")
    }

    return nil
}
