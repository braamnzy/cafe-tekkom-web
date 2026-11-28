package service

import (
    "kafe-backend/internal/dto"
    "kafe-backend/internal/model"
    "kafe-backend/internal/repository"
)

type MemberService interface {
    Daftar(page, limit int, search string, aktif *bool) ([]model.Member, int64, error)
    Detail(id uint) (*model.Member, error)
    Buat(req dto.MemberRequest) (*model.Member, error)
    Update(id uint, req dto.MemberRequest) (*model.Member, error)
    Hapus(id uint) error
}

type memberService struct {
    memberRepo repository.MemberRepo
}

func NewMemberService(memberRepo repository.MemberRepo) MemberService {
    return &memberService{memberRepo: memberRepo}
}

func (s *memberService) Daftar(page, limit int, search string, aktif *bool) ([]model.Member, int64, error) {
    return nil, 0, nil
}

func (s *memberService) Detail(id uint) (*model.Member, error) {
    return nil, nil
}

func (s *memberService) Buat(req dto.MemberRequest) (*model.Member, error) {
    return nil, nil
}

func (s *memberService) Update(id uint, req dto.MemberRequest) (*model.Member, error) {
    return nil, nil
}

func (s *memberService) Hapus(id uint) error {
    return nil
}
