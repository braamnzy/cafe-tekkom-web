package repository

import (
	"kafe-backend/internal/model"

	"gorm.io/gorm"
)

type PesananRepo interface {
	FindAll(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error)
	FindByID(id uint) (*model.Pesanan, error)
	CreateWithDetails(p *model.Pesanan, details []model.DetailPesanan) error
	UpdateStatus(id uint, status string) error
	Delete(id uint) error
}

type pesananRepo struct {
	db *gorm.DB
}

func NewPesananRepo(db *gorm.DB) PesananRepo {
	return &pesananRepo{db: db}
}

func (r *pesananRepo) FindAll(page, limit int, status string, userID uint, role string) ([]model.Pesanan, int64, error) {
	return nil, 0, nil
}

func (r *pesananRepo) FindByID(id uint) (*model.Pesanan, error) {
	return nil, nil
}

func (r *pesananRepo) CreateWithDetails(p *model.Pesanan, details []model.DetailPesanan) error {
	return nil
}

func (r *pesananRepo) UpdateStatus(id uint, status string) error {
	return nil
}

func (r *pesananRepo) Delete(id uint) error {
	return nil
}