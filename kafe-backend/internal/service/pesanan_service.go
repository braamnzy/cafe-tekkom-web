package service

import (
	"errors"

	"kafe-backend/internal/dto"
	"kafe-backend/internal/model"
	"kafe-backend/internal/repository"

	"gorm.io/gorm"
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
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	return s.pesananRepo.FindAll(page, limit, status, userID, role)
}

func (s *pesananService) Detail(id, userID uint, role string) (*model.Pesanan, error) {
	pesanan, err := s.pesananRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if pesanan == nil {
		return nil, gorm.ErrRecordNotFound
	}
	if role == "pelanggan" && pesanan.UserID != userID {
		return nil, errors.New("akses ditolak")
	}

	return pesanan, nil
}

func (s *pesananService) Buat(userID uint, req dto.PesananRequest) (*model.Pesanan, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("items pesanan tidak boleh kosong")
	}

	var (
		subtotal float64
		details  = make([]model.DetailPesanan, 0, len(req.Items))
	)
	for _, item := range req.Items {
		menu, err := s.menuRepo.FindByID(item.MenuID)
		if err != nil {
			return nil, err
		}
		if menu == nil {
			return nil, gorm.ErrRecordNotFound
		}

		subtotalItem := menu.Harga * float64(item.Jumlah)
		subtotal += subtotalItem
		details = append(details, model.DetailPesanan{
			MenuID:       item.MenuID,
			Jumlah:       item.Jumlah,
			HargaSatuan:  menu.Harga,
			SubtotalItem: subtotalItem,
		})
	}

	diskonPersen := 0
	var memberID *uint
	if req.MemberID != nil {
		member, err := s.memberRepo.FindByID(*req.MemberID)
		if err != nil {
			return nil, err
		}
		if member == nil {
			return nil, gorm.ErrRecordNotFound
		}
		if !member.Aktif {
			return nil, errors.New("member tidak aktif")
		}

		diskonPersen = member.Diskon
		if diskonPersen < 0 {
			diskonPersen = 0
		} else if diskonPersen > 100 {
			diskonPersen = 100
		}
		id := *req.MemberID
		memberID = &id
	}

	pesanan := &model.Pesanan{
		UserID:       userID,
		MemberID:     memberID,
		Subtotal:     subtotal,
		DiskonPersen: diskonPersen,
		Total:        subtotal - subtotal*float64(diskonPersen)/100,
		Status:       "menunggu",
	}
	if err := s.pesananRepo.CreateWithDetails(pesanan, details); err != nil {
		return nil, err
	}

	created, err := s.pesananRepo.FindByID(pesanan.ID)
	if err != nil {
		return nil, err
	}
	if created == nil {
		return nil, gorm.ErrRecordNotFound
	}

	return created, nil
}

func (s *pesananService) UpdateStatus(id uint, status string) (*model.Pesanan, error) {
	switch status {
	case "menunggu", "diproses", "selesai":
	default:
		return nil, errors.New("status tidak valid")
	}

	pesanan, err := s.pesananRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if pesanan == nil {
		return nil, gorm.ErrRecordNotFound
	}

	if err := s.pesananRepo.UpdateStatus(id, status); err != nil {
		return nil, err
	}
	pesanan.Status = status

	return pesanan, nil
}

func (s *pesananService) Hapus(id uint) error {
	pesanan, err := s.pesananRepo.FindByID(id)
	if err != nil {
		return err
	}
	if pesanan == nil {
		return gorm.ErrRecordNotFound
	}

	return s.pesananRepo.Delete(id)
}
