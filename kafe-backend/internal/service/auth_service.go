package service

import (
	"errors"
	"kafe-backend/internal/dto"
	"kafe-backend/internal/model"
	"kafe-backend/internal/repository"
	"kafe-backend/internal/utils"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	Register(req dto.RegisterRequest) (*model.User, string, error)
	Login(req dto.LoginRequest) (*model.User, string, error)
	Profil(userID uint) (*model.User, error)
}

type authService struct {
	repo repository.UserRepo
}

func NewAuthService(repo repository.UserRepo) AuthService {
	return &authService{repo: repo}
}

func (s *authService) Register(req dto.RegisterRequest) (*model.User, string, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))

	existing, err := s.repo.FindByEmail(email)
	if err == nil && existing != nil {
		return nil, "", errors.New("email sudah terdaftar")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", errors.New("gagal memproses password")
	}

	user := &model.User{
		Nama:     strings.TrimSpace(req.Nama),
		Email:    email,
		Password: string(hashed),
		Role:     "pelanggan",
	}

	if err := s.repo.Create(user); err != nil {
		return nil, "", err
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, "", errors.New("gagal membuat token")
	}

	return user, token, nil
}

func (s *authService) Login(req dto.LoginRequest) (*model.User, string, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))

	user, err := s.repo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("email atau password salah")
		}
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, "", errors.New("email atau password salah")
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, "", errors.New("gagal membuat token")
	}

	return user, token, nil
}

func (s *authService) Profil(userID uint) (*model.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user tidak ditemukan")
		}
		return nil, err
	}
	return user, nil
}