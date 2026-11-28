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
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	query := r.db.Model(&model.Pesanan{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if role == "pelanggan" {
		query = query.Where("user_id = ?", userID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var pesanan []model.Pesanan
	offset := (page - 1) * limit
	err := query.
		Preload("Member").
		Preload("Detail.Menu").
		Order("created_at DESC").
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&pesanan).Error
	if err != nil {
		return nil, 0, err
	}

	return pesanan, total, nil
}

func (r *pesananRepo) FindByID(id uint) (*model.Pesanan, error) {
	var pesanan model.Pesanan
	err := r.db.
		Preload("Member").
		Preload("Detail.Menu").
		First(&pesanan, id).Error
	if err != nil {
		return nil, err
	}

	return &pesanan, nil
}

func (r *pesananRepo) CreateWithDetails(p *model.Pesanan, details []model.DetailPesanan) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Member", "Detail").Create(p).Error; err != nil {
			return err
		}

		for i := range details {
			details[i].PesananID = p.ID
		}

		if len(details) > 0 {
			if err := tx.Omit("Menu").Create(&details).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *pesananRepo) UpdateStatus(id uint, status string) error {
	var pesanan model.Pesanan
	if err := r.db.First(&pesanan, id).Error; err != nil {
		return err
	}

	return r.db.Model(&pesanan).Update("status", status).Error
}

func (r *pesananRepo) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var pesanan model.Pesanan
		if err := tx.First(&pesanan, id).Error; err != nil {
			return err
		}

		if err := tx.Where("pesanan_id = ?", id).Delete(&model.DetailPesanan{}).Error; err != nil {
			return err
		}

		result := tx.Delete(&pesanan)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})
}
