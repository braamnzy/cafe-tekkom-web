package service

import (
	"errors"
	"kafe-backend/internal/dto"
	"kafe-backend/internal/model"
	"kafe-backend/internal/repository"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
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

// Menampilkan daftar member dengan normalisasi pagination.
func (s *memberService) Daftar(page, limit int, search string, aktif *bool) ([]model.Member, int64, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	return s.memberRepo.FindAll(page, limit, search, aktif)
}

// Menampilkan detail member berdasarkan ID.
func (s *memberService) Detail(id uint) (*model.Member, error) {
	member, err := s.memberRepo.FindByID(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("member tidak ditemukan")
	}

	if err != nil {
		return nil, err
	}

	return member, nil
}

// Menambahkan member dengan nomor telepon yang unik.
func (s *memberService) Buat(req dto.MemberRequest) (*model.Member, error) {
	existing, err := s.memberRepo.FindByTelepon(req.Telepon)

	if err == nil && existing != nil {
		return nil, errors.New("telepon sudah terdaftar")
	}

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	member := &model.Member{
		Nama:    req.Nama,
		Telepon: req.Telepon,
		Diskon:  req.Diskon,
		Aktif:   req.Aktif,
	}

	if err := s.memberRepo.Create(member); err != nil {
		return nil, handleMemberWriteError(err)
	}

	return member, nil
}

// Memperbarui member tanpa menduplikasi nomor telepon.
func (s *memberService) Update(id uint, req dto.MemberRequest) (*model.Member, error) {
	member, err := s.Detail(id)

	if err != nil {
		return nil, err
	}

	existing, err := s.memberRepo.FindByTelepon(req.Telepon)

	if err == nil && existing != nil && existing.ID != id {
		return nil, errors.New("telepon sudah terdaftar")
	}

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	member.Nama = req.Nama
	member.Telepon = req.Telepon
	member.Diskon = req.Diskon
	member.Aktif = req.Aktif

	if err := s.memberRepo.Update(member); err != nil {
		return nil, handleMemberWriteError(err)
	}

	return member, nil
}

// Menghapus member setelah memastikan data tersedia.
func (s *memberService) Hapus(id uint) error {
	if _, err := s.Detail(id); err != nil {
		return err
	}

	return s.memberRepo.Delete(id)
}

// Menangani duplikasi nomor telepon dari constraint database.
func handleMemberWriteError(err error) error {
	var mysqlErr *mysql.MySQLError

	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return errors.New("telepon sudah terdaftar")
	}

	return err
}
