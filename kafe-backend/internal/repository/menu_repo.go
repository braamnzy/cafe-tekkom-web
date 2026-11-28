package repository

import (
	"kafe-backend/internal/model"

	"gorm.io/gorm"
)

type MenuRepo interface {
	FindAll(page, limit int, search, kategori string) ([]model.Menu, int64, error)
	FindByID(id uint) (*model.Menu, error)
	Create(m *model.Menu) error
	Update(m *model.Menu) error
	Delete(id uint) error
}

type menuRepo struct {
	db *gorm.DB
}

func NewMenuRepo(db *gorm.DB) MenuRepo {
	return &menuRepo{db: db}
}

func (r *menuRepo) FindAll(page, limit int, search, kategori string) ([]model.Menu, int64, error) {
	return nil, 0, nil
}

func (r *menuRepo) FindByID(id uint) (*model.Menu, error) {
	return nil, nil
}

func (r *menuRepo) Create(m *model.Menu) error {
	return nil
}

func (r *menuRepo) Update(m *model.Menu) error {
	return nil
}

func (r *menuRepo) Delete(id uint) error {
	return nil
}