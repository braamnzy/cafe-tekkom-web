package repository

import (
	"kafe-backend/internal/model"

	"gorm.io/gorm"
)

type UserRepo interface {
	FindByEmail(email string) (*model.User, error)
	FindByID(id uint) (*model.User, error)
	Create(u *model.User) error
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) UserRepo {
	return &userRepo{db: db}
}

func (r *userRepo) FindByEmail(email string) (*model.User, error) {
	return nil, nil
}

func (r *userRepo) FindByID(id uint) (*model.User, error) {
	return nil, nil
}

func (r *userRepo) Create(u *model.User) error {
	return nil
}