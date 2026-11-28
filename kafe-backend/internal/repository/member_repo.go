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

// Menampilkan daftar member dengan pagination, search, dan filter aktif.
func (r *memberRepo) FindAll(page, limit int, search string, aktif *bool) ([]model.Member, int64, error) {
	members := make([]model.Member, 0)
	var total int64

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	query := r.db.Model(&model.Member{})

	if search != "" {
		keyword := "%" + search + "%"
		query = query.Where(
			"(nama LIKE ? OR telepon LIKE ?)",
			keyword, keyword,
		)
	}

	if aktif != nil {
		query = query.Where("aktif = ?", *aktif)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit

	err := query.
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&members).Error

	if err != nil {
		return nil, 0, err
	}

	return members, total, nil
}

// Mencari member berdasarkan ID.
func (r *memberRepo) FindByID(id uint) (*model.Member, error) {
	var member model.Member

	if err := r.db.First(&member, id).Error; err != nil {
		return nil, err
	}

	return &member, nil
}

// Mencari member berdasarkan nomor telepon.
func (r *memberRepo) FindByTelepon(telp string) (*model.Member, error) {
	var member model.Member

	err := r.db.
		Where("telepon = ?", telp).
		First(&member).Error

	if err != nil {
		return nil, err
	}

	return &member, nil
}

// Menambahkan member baru.
func (r *memberRepo) Create(m *model.Member) error {
	return r.db.Create(m).Error
}

// Memperbarui data member.
func (r *memberRepo) Update(m *model.Member) error {
	return r.db.Model(&model.Member{}).
		Where("id = ?", m.ID).
		Select("nama", "telepon", "diskon", "aktif").
		Updates(m).Error
}

// Menghapus member berdasarkan ID.
func (r *memberRepo) Delete(id uint) error {
	return r.db.Delete(&model.Member{}, id).Error
}
