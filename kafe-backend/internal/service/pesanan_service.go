package service

import (
    "kafe-backend/internal/dto"
    "kafe-backend/internal/model"
    "kafe-backend/internal/repository"
)

type PesananService interface {
    Daftar(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error)
    Detail(id, userID uint, role string) (*model.Pesanan, error)
    Buat(userID uint, req dto.PesananRequest) (*model.Pesanan, error)
    UpdateStatus(id uint, status string) (*model.Pesanan, error)
    Hapus(id uint) error
}

type pesananService struct {
    pesananRepo repository.PesananRepo
    menuRepo    repository.MenuRepo
    memberRepo  repository.MemberRepo
}

func NewPesananService(pesananRepo repository.PesananRepo, menuRepo repository.MenuRepo, memberRepo repository.MemberRepo) PesananService {
    return &pesananService{
        pesananRepo: pesananRepo,
        menuRepo:    menuRepo,
        memberRepo:  memberRepo,
    }
}

func (s *pesananService) Daftar(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error) {
    return nil, 0, nil
}

func (s *pesananService) Detail(id, userID uint, role string) (*model.Pesanan, error) {
    return nil, nil
}

func (s *pesananService) Buat(userID uint, req dto.PesananRequest) (*model.Pesanan, error) {
    return nil, nil
}

func (s *pesananService) UpdateStatus(id uint, status string) (*model.Pesanan, error) {
    return nil, nil
}

func (s *pesananService) Hapus(id uint) error {
    return nil
}
