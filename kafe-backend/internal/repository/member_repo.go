package repository

import (
	"kafe-backend/internal/model"

	"gorm.io/gorm"
)

type MemberRepo interface {
	FindAll(page, limit int, search string, aktif *bool) ([]model.Member, int64, error)
	FindByID(id uint) (*model.Member, error)
	FindByTelepon(telp string) (*model.Member, error)
	Create(m *model.Member) error
	Update(m *model.Member) error
	Delete(id uint) error
}

type memberRepo struct {
	db *gorm.DB
}

func NewMemberRepo(db *gorm.DB) MemberRepo {
	return &memberRepo{db: db}
}

func (r *memberRepo) FindAll(page, limit int, search string, aktif *bool) ([]model.Member, int64, error) {
	return nil, 0, nil
}

func (r *memberRepo) FindByID(id uint) (*model.Member, error) {
	return nil, nil
}

func (r *memberRepo) FindByTelepon(telp string) (*model.Member, error) {
	return nil, nil
}

func (r *memberRepo) Create(m *model.Member) error {
	return nil
}

func (r *memberRepo) Update(m *model.Member) error {
	return nil
}

func (r *memberRepo) Delete(id uint) error {
	return nil
}