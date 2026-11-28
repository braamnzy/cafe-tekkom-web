package service

import (
    "kafe-backend/internal/dto"
    "kafe-backend/internal/model"
    "kafe-backend/internal/repository"
)

type AuthService interface {
    Register(req dto.RegisterRequest) (*model.User, string, error)
    Login(req dto.LoginRequest) (*model.User, string, error)
    Profil(userID uint) (*model.User, error)
}

type authService struct {
    userRepo repository.UserRepo
}

func NewAuthService(userRepo repository.UserRepo) AuthService {
    return &authService{userRepo: userRepo}
}

func (s *authService) Register(req dto.RegisterRequest) (*model.User, string, error) {
    return nil, "", nil
}

func (s *authService) Login(req dto.LoginRequest) (*model.User, string, error) {
    return nil, "", nil
}

func (s *authService) Profil(userID uint) (*model.User, error) {
    return nil, nil
}
