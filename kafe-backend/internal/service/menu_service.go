package service

import (
    "kafe-backend/internal/dto"
    "kafe-backend/internal/model"
    "kafe-backend/internal/repository"
)

type MenuService interface {
    Daftar(page, limit int, search, kategori string) ([]model.Menu, int64, error)
    Detail(id uint) (*model.Menu, error)
    Buat(req dto.MenuRequest) (*model.Menu, error)
    Update(id uint, req dto.MenuRequest) (*model.Menu, error)
    Hapus(id uint) error
}

type menuService struct {
    menuRepo repository.MenuRepo
}

func NewMenuService(menuRepo repository.MenuRepo) MenuService {
    return &menuService{menuRepo: menuRepo}
}

func (s *menuService) Daftar(page, limit int, search, kategori string) ([]model.Menu, int64, error) {
    return nil, 0, nil
}

func (s *menuService) Detail(id uint) (*model.Menu, error) {
    return nil, nil
}

func (s *menuService) Buat(req dto.MenuRequest) (*model.Menu, error) {
    return nil, nil
}

func (s *menuService) Update(id uint, req dto.MenuRequest) (*model.Menu, error) {
    return nil, nil
}

func (s *menuService) Hapus(id uint) error {
    return nil
}
