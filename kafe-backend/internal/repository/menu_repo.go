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
	var menus []model.Menu
	var total int64

	query := r.db.Model(&model.Menu{})

	if search != "" {
		query = query.Where("nama LIKE ?", "%"+search+"%")
	}
	if kategori != "" {
		query = query.Where("kategori = ?", kategori)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Order("id DESC").Limit(limit).Offset(offset).Find(&menus).Error; err != nil {
		return nil, 0, err
	}

	return menus, total, nil
}

func (r *menuRepo) FindByID(id uint) (*model.Menu, error) {
	var menu model.Menu
	if err := r.db.First(&menu, id).Error; err != nil {
		return nil, err
	}
	return &menu, nil
}

func (r *menuRepo) Create(m *model.Menu) error {
	return r.db.Create(m).Error
}

func (r *menuRepo) Update(m *model.Menu) error {
	return r.db.Save(m).Error
}

func (r *menuRepo) Delete(id uint) error {
	return r.db.Delete(&model.Menu{}, id).Error
}